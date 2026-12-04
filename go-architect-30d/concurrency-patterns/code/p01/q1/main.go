package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Order struct {
	ID     int
	UserID int
}

type NotifyResult struct {
	OrderID int
	Err     error
}

// sendSMS 模拟短信网关（已实现，无需修改）
func sendSMS(ctx context.Context, o Order) error {
	select {
	case <-time.After(20 * time.Millisecond):
		if o.ID%7 == 0 {
			return fmt.Errorf("order %d: gateway 503", o.ID)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func NotifyAll(ctx context.Context, orders []Order, workers int) []NotifyResult {
	jobs := make(chan Order, workers)
	results := make(chan NotifyResult, workers)
	var wg sync.WaitGroup

	// 1) 生产者：把订单放上传送带
	go func() {
		defer close(jobs) // 💡 谁写谁关：生产者是 jobs 的唯一写方
		for _, o := range orders {
			select {
			case jobs <- o:
			case <-ctx.Done(): // 💡 整体超时后不再投递新订单
				return
			}
		}
	}()

	// 2) 固定 workers 个工人
	for i := 0; i < workers; i++ {
		wg.Add(1) // ⚠ 必须写在 go 语句之前
		go func() {
			defer wg.Done()
			for o := range jobs {
				err := sendSMS(ctx, o)
				results <- NotifyResult{OrderID: o.ID, Err: err}
			}
		}()
	}

	// 3) 协调者：等所有工人退出后关闭 results
	go func() {
		wg.Wait()
		close(results) // ⚠ 顺序不能反，否则 worker 写已关闭的 channel 会 panic
	}()

	// 4) 主 goroutine 收集结果（必须和第 3 步并行，否则会死锁）
	out := make([]NotifyResult, 0, len(orders))
	for r := range results {
		out = append(out, r)
	}
	return out
}

func main() {
	orders := make([]Order, 50)
	for i := range orders {
		orders[i] = Order{ID: i + 1, UserID: 1000 + i}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	start := time.Now()
	res := NotifyAll(ctx, orders, 5)
	failed := 0
	for _, r := range res {
		if r.Err != nil {
			failed++
		}
	}
	// 50 单 / 5 并发 × 20ms ≈ 200ms
	fmt.Printf("total=%d failed=%d cost≈%dms\n", len(res), failed, time.Since(start).Milliseconds()/10*10)
}
