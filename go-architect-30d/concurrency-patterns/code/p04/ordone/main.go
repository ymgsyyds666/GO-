package main

import (
	"context"
	"fmt"
	"time"
)

// OrDone 让调用方可以放心地写 for v := range OrDone(ctx, c)
// 不用在每个循环里都写一遍双层 select
func OrDone[T any](ctx context.Context, c <-chan T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-c:
				if !ok {
					return
				}
				select { // ⚠ 内层也要 select：拿到值之后，发给下游也可能阻塞
				case out <- v:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}

// 模拟第三方 SDK：返回一个永不关闭的价格推送 channel
func subscribePrice() <-chan float64 {
	c := make(chan float64)
	go func() {
		p := 100.0
		for {
			p += 0.5
			c <- p
			time.Sleep(10 * time.Millisecond)
		}
	}()
	return c
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 55*time.Millisecond)
	defer cancel()
	n := 0
	for p := range OrDone(ctx, subscribePrice()) {
		n++
		_ = p
	}
	fmt.Println("超时后正常退出，收到条数 > 3:", n > 3)
}
