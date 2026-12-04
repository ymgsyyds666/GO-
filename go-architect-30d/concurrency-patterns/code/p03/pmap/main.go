package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// ParallelMap：签名和 Map 一样，可以直接替换流水线中的某一段
func ParallelMap[A, B any](ctx context.Context, in <-chan A, n int, f func(context.Context, A) B) <-chan B {
	out := make(chan B)
	var wg sync.WaitGroup
	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()
			for v := range in { // 💡 n 个 goroutine range 同一个 channel = 竞争消费
				select {
				case out <- f(ctx, v):
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	go func() { wg.Wait(); close(out) }()
	return out
}

func main() {
	ctx := context.Background()
	in := make(chan int)
	go func() {
		defer close(in)
		for i := 1; i <= 20; i++ {
			in <- i
		}
	}()
	start := time.Now()
	sum := 0
	slowAPI := func(ctx context.Context, x int) int { time.Sleep(50 * time.Millisecond); return x * 10 }
	for v := range ParallelMap(ctx, in, 10, slowAPI) {
		sum += v
	}
	// 串行需要 20×50ms = 1s；10 路并行约 100ms
	fmt.Println("sum:", sum, "fast:", time.Since(start) < 300*time.Millisecond)
}
