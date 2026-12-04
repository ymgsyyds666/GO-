package main

import (
	"context"
	"fmt"
)

// Source：没有输入，只有输出
func gen(ctx context.Context, nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out) // 自己的 out 自己关
		for _, n := range nums {
			select {
			case out <- n:
			case <-ctx.Done(): // 下游不要了 → 我也退出
				return
			}
		}
	}()
	return out // 返回只读，调用方无法 close
}

// Stage：输入 <-chan int，输出 <-chan int
func sq(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			select {
			case out <- n * n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // 💡 main 返回时通知所有 stage 退出

	// 组合：Stage 的形状一样，所以可以嵌套
	for v := range sq(ctx, sq(ctx, gen(ctx, 1, 2, 3, 4, 5))) {
		fmt.Println(v)
		if v > 100 {
			break // 提前退出：靠 defer cancel() 让上游 goroutine 全部退出
		}
	}
}
