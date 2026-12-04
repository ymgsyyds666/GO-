package main

import (
	"fmt"
	"sync"
	"time"
)

type Bucket struct {
	mu     sync.Mutex
	rate   float64 // 每秒补充的令牌数
	burst  float64
	tokens float64 // ⚠ 不能用 int：rate=1/60 时，每次补充的量都会被截断为 0
	last   time.Time
}

func NewBucket(rate float64, burst int, now time.Time) *Bucket {
	return &Bucket{rate: rate, burst: float64(burst), tokens: float64(burst), last: now} // 💡 初始是满桶
}

func (b *Bucket) AllowAt(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 { // 💡 时钟回拨时 elapsed < 0，不要补充，否则令牌会变少
		b.tokens = min(b.burst, b.tokens+elapsed*b.rate) // ⚠ 封顶 burst
		b.last = now
	}
	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

func main() {
	t0 := time.Date(2026, 12, 4, 10, 0, 0, 0, time.Local)
	b := NewBucket(1.0/60, 2, t0) // 每 60 秒 1 个，突发 2 个

	at := func(sec int) bool { return b.AllowAt(t0.Add(time.Duration(sec) * time.Second)) }
	fmt.Println("0s:", at(0), "| 1s:", at(1), "| 2s:", at(2)) // true true false
	fmt.Println("30s:", at(30), "| 62s:", at(62))             // false true
	fmt.Println("一天后连发 3 次:", at(86400), at(86400), at(86400)) // true true false（封顶 burst）
}
