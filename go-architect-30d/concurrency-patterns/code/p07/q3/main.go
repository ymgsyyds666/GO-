package main

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
	"golang.org/x/time/rate"
)

var inflight, peak atomic.Int32

func fetchBill(ctx context.Context, merchant int) error {
	n := inflight.Add(1)
	defer inflight.Add(-1)
	for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
	}
	select {
	case <-time.After(20 * time.Millisecond): // 接口耗时
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func FetchAll(ctx context.Context, merchants []int) error {
	lim := rate.NewLimiter(20, 1) // 💡 20 QPS；burst=1 表示严格均匀，不允许突发
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(3) // 💡 并发上限：最多 3 个连接

	for _, m := range merchants {
		g.Go(func() error {
			if err := lim.Wait(ctx); err != nil { // 💡 拿到令牌才发请求；ctx 取消时立刻返回
				return err
			}
			return fetchBill(ctx, m)
		})
	}
	return g.Wait()
}

func main() {
	ms := make([]int, 30)
	for i := range ms {
		ms[i] = i
	}
	start := time.Now()
	err := FetchAll(context.Background(), ms)
	cost := time.Since(start)
	// 30 个请求 @ 20 QPS ≈ 1.45s（第一个不用等）
	fmt.Println("err:", err, "| 并发峰值 ≤ 3:", peak.Load() <= 3, "| 耗时 ≥ 1.4s:", cost >= 1400*time.Millisecond)
}
