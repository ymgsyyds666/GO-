package main

import (
	"context"
	"fmt"
	"time"
)

type Tick struct {
	Symbol string
	Price  float64
}

func OrDone[T any](ctx context.Context, c <-chan T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out) // 💡 out 归 OrDone 所有；c 不归它所有，所以绝对不能关闭 c
		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-c:
				if !ok { // SDK 断开连接，关闭了 c
					return
				}
				select { // ⚠ 第二层 select：下游可能已经不读了
				case out <- v:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}

// Forward：把行情推给一个 WebSocket 连接。用户断开时（ctx 取消）返回
func Forward(ctx context.Context, sdk <-chan Tick, push func(Tick)) int {
	n := 0
	for t := range OrDone(ctx, sdk) { // 💡 有了 OrDone，循环体就和普通 range 一样简洁
		push(t)
		n++
	}
	return n
}

func main() {
	sdk := make(chan Tick)
	go func() { // 模拟 SDK：持续推送，从不关闭
		for i := 0; ; i++ {
			sdk <- Tick{Symbol: "600519", Price: 1500 + float64(i)}
			time.Sleep(5 * time.Millisecond)
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(40*time.Millisecond, cancel) // 模拟 40ms 后用户关闭了页面
	n := Forward(ctx, sdk, func(Tick) {})
	fmt.Println("用户断开，转发了约", n/5*5, "条，Forward 正常返回")
}
