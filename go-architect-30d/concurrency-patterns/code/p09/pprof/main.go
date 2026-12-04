package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"strings"
	"time"
)

// 有泄漏的版本：First 模式中结果 channel 没有缓冲
func queryLeaky(ctx context.Context) string {
	ch := make(chan string) // ❌ 这就是泄漏的原因
	for _, d := range []time.Duration{1, 5, 9} {
		go func() {
			time.Sleep(d * time.Millisecond)
			ch <- "ok" // 输掉比赛的 goroutine 永远阻塞在这里
		}()
	}
	return <-ch
}

func main() {
	before := runtime.NumGoroutine()
	for range 100 {
		queryLeaky(context.Background())
	}
	time.Sleep(20 * time.Millisecond) // 等失败者都执行到 ch <- 这一行
	after := runtime.NumGoroutine()
	fmt.Printf("goroutine: %d → %d（泄漏约 %d 个）\n", before, after, after-before)

	// 打印 goroutine profile：debug=1 会按相同的堆栈分组，并显示每组的数量
	var sb strings.Builder
	_ = pprof.Lookup("goroutine").WriteTo(&sb, 1)
	for _, line := range strings.Split(sb.String(), "\n") {
		if strings.Contains(line, "main.queryLeaky") || strings.HasPrefix(line, "200 @") {
			fmt.Println(strings.TrimSpace(line))
		}
	}
	_ = os.Stdout.Sync()
	// 💡 修复方法：ch := make(chan string, 3)（缓冲 = 参赛者数量），见第 04 章
}
