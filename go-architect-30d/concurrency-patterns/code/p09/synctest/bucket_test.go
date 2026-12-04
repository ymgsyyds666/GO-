package bucket

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestAllowBurst(t *testing.T) {
	tests := []struct {
		name  string
		rate  float64
		burst int
		calls int
		want  int // 期望放行的次数
	}{
		{"突发内全部放行", 10, 5, 5, 5},
		{"超过突发被拒绝", 10, 5, 8, 5},
		{"burst=1", 10, 1, 3, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := New(tt.rate, tt.burst)
			got := 0
			for range tt.calls {
				if b.Allow() {
					got++
				}
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want) // 💡 Errorf 记录失败后继续执行；Fatalf 会立即终止当前测试
			}
		})
	}
}

func TestRefillWithFakeClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // 💡 气泡内的 time.Now / Sleep 都使用假时钟
		b := New(1, 1) // 每秒 1 个
		if !b.Allow() {
			t.Fatal("first should pass")
		}
		if b.Allow() {
			t.Fatal("second should be limited")
		}
		time.Sleep(time.Second) // 💡 虚拟时间：瞬间"过去"1 秒
		if !b.Allow() {
			t.Fatal("should refill after 1s")
		}
	})
}

func TestWaitTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(0.1, 1) // 每 10 秒 1 个
		b.Allow()        // 用掉唯一的令牌
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()

		start := time.Now()
		err := b.Wait(ctx)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("want deadline exceeded, got %v", err)
		}
		if d := time.Since(start); d != 3*time.Second { // 💡 假时钟是精确的，可以直接用 == 比较
			t.Fatalf("waited %v", d)
		}
	})
}

func BenchmarkAllowParallel(b *testing.B) {
	bk := New(1e9, 1e9)
	b.RunParallel(func(pb *testing.PB) { // 💡 多个 goroutine 并发调用，测出锁竞争下的性能
		for pb.Next() {
			bk.Allow()
		}
	})
}
