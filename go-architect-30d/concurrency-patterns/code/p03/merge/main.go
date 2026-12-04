package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Merge：把任意多个 channel 合并成一个。可变参数 + 泛型 = 通用适配器
func Merge[T any](ctx context.Context, cs ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	wg.Add(len(cs))
	for _, c := range cs {
		go func(c <-chan T) { // 💡 每个输入一个转发 goroutine
			defer wg.Done()
			for v := range c {
				select {
				case out <- v:
				case <-ctx.Done():
					return
				}
			}
		}(c)
	}
	go func() {
		wg.Wait() // 所有转发者都结束了
		close(out)
	}()
	return out
}

// 一个模拟的数据源：每隔 d 产生一个值
func source(ctx context.Context, name string, n int, d time.Duration) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for i := range n {
			time.Sleep(d)
			select {
			case out <- fmt.Sprintf("%s-%d", name, i):
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a := source(ctx, "mysql", 3, 10*time.Millisecond)
	b := source(ctx, "redis", 3, 15*time.Millisecond)
	c := source(ctx, "es", 2, 20*time.Millisecond)
	cnt := 0
	for v := range Merge(ctx, a, b, c) {
		fmt.Println(v)
		cnt++
	}
	fmt.Println("total:", cnt) // 8
}
