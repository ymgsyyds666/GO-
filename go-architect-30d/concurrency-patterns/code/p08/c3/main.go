package main

import (
	"context"
	"fmt"
	"net/url"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type Page struct {
	Host  string
	Price int
	Err   error
}

type HostLimiters struct {
	mu sync.Mutex
	m  map[string]*rate.Limiter
	r  rate.Limit
	b  int
}

func (h *HostLimiters) Get(host string) *rate.Limiter {
	h.mu.Lock()
	defer h.mu.Unlock()
	l, ok := h.m[host]
	if !ok {
		l = rate.NewLimiter(h.r, h.b)
		h.m[host] = l
	}
	return l
}

func fetch(ctx context.Context, u string) (int, error) {
	select {
	case <-time.After(5 * time.Millisecond):
		return 100, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func Crawl(ctx context.Context, urls []string, workers int, perHost rate.Limit) map[string]int {
	jobs := make(chan string)
	results := make(chan Page, workers)
	lims := &HostLimiters{m: map[string]*rate.Limiter{}, r: perHost, b: 1}

	// 生产者
	go func() {
		defer close(jobs)
		for _, u := range urls {
			select {
			case jobs <- u:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Worker Pool
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				pu, err := url.Parse(u)
				if err != nil {
					continue
				}
				host := pu.Host
				if err := lims.Get(host).Wait(ctx); err != nil {
					return // 💡 ctx 取消了（或者等待时间超过了 deadline）：worker 退出
				}
				price, err := fetch(ctx, u)
				select {
				case results <- Page{Host: host, Price: price, Err: err}:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	// 协调者
	go func() {
		wg.Wait()
		close(results)
	}()

	// Fan-in 汇总：唯一一个访问 stat 的 goroutine
	stat := map[string]int{}
	for p := range results {
		if p.Err == nil {
			stat[p.Host]++ // 💡 只有这一个 goroutine 写 map，不需要加锁
		}
	}
	return stat
}

func main() {
	var urls []string
	for i := range 40 {
		urls = append(urls, fmt.Sprintf("https://a.com/item/%d", i))
		if i < 10 {
			urls = append(urls, fmt.Sprintf("https://b.com/item/%d", i))
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	start := time.Now()
	stat := Crawl(ctx, urls, 8, 40) // 每个域名 40 QPS
	// a.com 有 40 个 URL，但 500ms × 40 QPS ≈ 20 个；b.com 只有 10 个，可以全部抓完
	fmt.Println("b.com:", stat["b.com"], "| a.com 被限速(<40):", stat["a.com"] < 40, "| 按时结束:", time.Since(start) < 700*time.Millisecond)
}
