package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func First[T any](ctx context.Context, fns ...func(context.Context) (T, error)) (T, error) {
	var zero T
	if len(fns) == 0 {
		return zero, errors.New("first: no contenders")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // 任何返回路径都会通知其余参赛者停止

	type result struct {
		v   T
		err error
	}
	ch := make(chan result, len(fns)) // ⚠ 缓冲 = 参赛者数量，失败者的发送永远不阻塞
	for _, f := range fns {
		go func() {
			v, err := f(ctx)
			ch <- result{v, err}
		}()
	}

	var errs []error
	for range fns { // 最多收 len(fns) 次
		select {
		case r := <-ch:
			if r.err == nil {
				return r.v, nil // 首个成功
			}
			errs = append(errs, r.err)
		case <-ctx.Done():
			return zero, ctx.Err() // 外层超时
		}
	}
	return zero, errors.Join(errs...) // 全部失败
}

func mirror(name string, d time.Duration, fail bool) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		select {
		case <-time.After(d):
			if fail {
				return "", fmt.Errorf("%s: 500", name)
			}
			return name, nil
		case <-ctx.Done():
			fmt.Println("  ", name, "被取消")
			return "", ctx.Err()
		}
	}
}

func main() {
	v, err := First(context.Background(),
		mirror("cdn-bj", 80*time.Millisecond, false),
		mirror("cdn-sh", 20*time.Millisecond, true), // 最快，但返回失败
		mirror("cdn-gz", 40*time.Millisecond, false),
	)
	fmt.Println("winner:", v, err)
	time.Sleep(10 * time.Millisecond) // 等待"被取消"的打印
}
