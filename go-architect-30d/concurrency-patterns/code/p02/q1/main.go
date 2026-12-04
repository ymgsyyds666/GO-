package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

type Access struct {
	Path   string
	Status int
}

// Source：读取日志行（真实场景是 bufio.Scanner 读文件）
func readLines(ctx context.Context, lines []string) <-chan string { // 💡 对外暴露只读方向
	out := make(chan string)
	go func() {
		defer close(out)
		for _, l := range lines {
			select {
			case out <- l:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Stage：解析。格式不对的行跳过，不往下游发
func parse(ctx context.Context, in <-chan string) <-chan Access {
	out := make(chan Access)
	go func() {
		defer close(out)
		for line := range in {
			f := strings.Fields(line) // 格式: "GET /api/order 502"
			if len(f) != 3 {
				continue // 💡 脏数据跳过，不是 return（return 会让整条线停掉）
			}
			code, err := strconv.Atoi(f[2])
			if err != nil {
				continue
			}
			select {
			case out <- Access{Path: f[1], Status: code}:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Stage：只保留 5xx
func only5xx(ctx context.Context, in <-chan Access) <-chan Access {
	out := make(chan Access)
	go func() {
		defer close(out)
		for a := range in {
			if a.Status < 500 {
				continue
			}
			select {
			case out <- a:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Sink：在调用方 goroutine 里运行，返回时整条线就结束了
func count(ctx context.Context, in <-chan Access) map[string]int {
	stat := map[string]int{} // 💡 只有 Sink 这一个 goroutine 写 map，不需要加锁
	for {
		select {
		case a, ok := <-in:
			if !ok { // 上游关闭 = 数据处理完了
				return stat
			}
			stat[a.Path]++
		case <-ctx.Done():
			return stat
		}
	}
}

func main() {
	logs := []string{
		"GET /api/order 200", "POST /api/pay 502", "bad line",
		"GET /api/order 500", "POST /api/pay 503", "GET /api/user 404",
		"POST /api/pay 502", "GET /api/order abc",
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stat := count(ctx, only5xx(ctx, parse(ctx, readLines(ctx, logs))))
	fmt.Println("/api/pay:", stat["/api/pay"], "/api/order:", stat["/api/order"])
}
