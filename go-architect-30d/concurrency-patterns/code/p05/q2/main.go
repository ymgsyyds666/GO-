package main

import (
	"context"
	"fmt"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
)

// safe 把 panic 转换成 error。⚠ errgroup 本身不会 recover
func safe(f func() error) func() error {
	return func() (err error) { // 💡 命名返回值：defer 里才能修改返回的 err
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic: %v\n%s", r, debug.Stack())
			}
		}()
		return f()
	}
}

var running, peak atomic.Int32

func push(ctx context.Context, merchantID int) error {
	n := running.Add(1)
	defer running.Add(-1)
	for { // 记录并发峰值（用 CAS 更新最大值）
		p := peak.Load()
		if n <= p || peak.CompareAndSwap(p, n) {
			break
		}
	}
	if merchantID == 37 {
		var m map[string]int
		m["x"] = 1 // 模拟 SDK 中的 bug：向 nil map 赋值导致 panic
	}
	select {
	case <-time.After(5 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func PushBills(ctx context.Context, ids []int, limit int) error {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(limit) // ⚠ 必须在第一次 g.Go 之前调用
	for _, id := range ids {
		if ctx.Err() != nil { // 💡 已经有任务失败：不再启动新任务，直接停止派发
			break
		}
		g.Go(safe(func() error {
			return push(ctx, id)
		}))
	}
	return g.Wait()
}

func main() {
	ids := make([]int, 200)
	for i := range ids {
		ids[i] = i
	}
	err := PushBills(context.Background(), ids, 10)
	fmt.Println("出错了:", err != nil, "| 并发峰值 ≤ 10:", peak.Load() <= 10)
	if err != nil {
		fmt.Println(strings.SplitN(err.Error(), "\n", 2)[0]) // 只打印第一行，堆栈太长
	}
}
