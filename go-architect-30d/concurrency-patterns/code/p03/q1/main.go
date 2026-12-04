package main

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

type SourceResult struct {
	Source string
	Items  []string
	Err    error // 💡 错误也作为数据传递，由调用方决定怎么降级
}

type Fetcher func(ctx context.Context, kw string) ([]string, error)

func fanOut(ctx context.Context, kw string, fs map[string]Fetcher) <-chan SourceResult {
	out := make(chan SourceResult, len(fs)) // 💡 缓冲 = 发送方的数量，保证发送永远不会阻塞
	var wg sync.WaitGroup
	for name, f := range fs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			items, err := f(ctx, kw)
			out <- SourceResult{Source: name, Items: items, Err: err}
		}()
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func Search(ctx context.Context, kw string, fs map[string]Fetcher) ([]string, []string) {
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	var items, failed []string
	for r := range fanOut(ctx, kw, fs) { // Fan-in：在一个循环里汇总
		if r.Err != nil {
			failed = append(failed, r.Source) // 降级：记录下来，继续处理其他数据源
			continue
		}
		items = append(items, r.Items...)
	}
	sort.Strings(failed)
	return items, failed
}

func mk(d time.Duration, items []string, err error) Fetcher {
	return func(ctx context.Context, kw string) ([]string, error) {
		select {
		case <-time.After(d):
			return items, err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func main() {
	fs := map[string]Fetcher{
		"mysql": mk(10*time.Millisecond, []string{"iPhone 16"}, nil),
		"es":    mk(30*time.Millisecond, []string{"iPhone 16 Pro", "iPhone 壳"}, nil),
		"rec":   mk(5*time.Millisecond, nil, errors.New("rec: 503")),
		"slow":  mk(500*time.Millisecond, []string{"永远等不到"}, nil),
	}
	start := time.Now()
	items, failed := Search(context.Background(), "iphone", fs)
	fmt.Println("items:", len(items), "failed:", failed, "≤150ms:", time.Since(start) < 150*time.Millisecond)
}
