package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Bucket struct {
	mu     sync.Mutex
	rate   float64 // tokens per second
	burst  float64
	tokens float64
	last   time.Time
}

func NewBucket(rate float64, burst int) *Bucket {
	return &Bucket{rate: rate, burst: float64(burst), tokens: float64(burst), last: time.Now()}
}

// refill 调用方必须持有 mu
func (b *Bucket) refill(now time.Time) {
	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens = min(b.burst, b.tokens+elapsed*b.rate) // ⚠ 上限是 burst，否则闲置一晚上会攒下几万个令牌
		b.last = now
	}
}

func (b *Bucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill(time.Now())
	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

// Wait 预约一个令牌，然后在锁外等待
func (b *Bucket) Wait(ctx context.Context) error {
	b.mu.Lock()
	now := time.Now()
	b.refill(now)
	b.tokens-- // 💡 先扣（可以扣成负数 = 预约了未来的令牌），这样排队的请求之间是公平的
	var wait time.Duration
	if b.tokens < 0 {
		wait = time.Duration(-b.tokens / b.rate * float64(time.Second))
	}
	b.mu.Unlock() // ⚠ 绝对不能持有锁去 sleep，否则其他所有请求都会被卡住

	if wait == 0 {
		return nil
	}
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		b.mu.Lock()
		b.tokens++ // 归还预约的令牌
		b.mu.Unlock()
		return ctx.Err()
	}
}

func main() {
	b := NewBucket(10, 3) // 10 个/秒，突发 3 个
	pass := 0
	for range 10 {
		if b.Allow() {
			pass++
		}
	}
	fmt.Println("瞬间 10 个请求，放行:", pass) // 3

	start := time.Now()
	for range 5 {
		_ = b.Wait(context.Background())
	}
	// 桶已空，5 个令牌需要约 500ms
	fmt.Println("Wait 5 个耗时约 500ms:", time.Since(start).Round(100*time.Millisecond))
}
