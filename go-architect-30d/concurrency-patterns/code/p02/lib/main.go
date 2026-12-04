package main

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

// send 是所有 stage 共用的"可取消发送"。返回 false 表示应当退出
func send[T any](ctx context.Context, out chan<- T, v T) bool {
	select {
	case out <- v:
		return true
	case <-ctx.Done():
		return false
	}
}

// FromSlice：Source
func FromSlice[T any](ctx context.Context, items []T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for _, v := range items {
			if !send(ctx, out, v) {
				return
			}
		}
	}()
	return out
}

// Map：一对一变换
func Map[A, B any](ctx context.Context, in <-chan A, f func(A) B) <-chan B {
	out := make(chan B)
	go func() {
		defer close(out)
		for v := range in {
			if !send(ctx, out, f(v)) {
				return
			}
		}
	}()
	return out
}

// Filter：保留满足条件的元素
func Filter[T any](ctx context.Context, in <-chan T, keep func(T) bool) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for v := range in {
			if keep(v) && !send(ctx, out, v) {
				return
			}
		}
	}()
	return out
}

// Batch：攒批。数量够 size 或者等了 maxWait 就向下游发送一批（批量写库的标准前置步骤）
func Batch[T any](ctx context.Context, in <-chan T, size int, maxWait time.Duration) <-chan []T {
	out := make(chan []T)
	go func() {
		defer close(out)
		buf := make([]T, 0, size)
		ticker := time.NewTicker(maxWait)
		defer ticker.Stop()

		flush := func() bool {
			if len(buf) == 0 {
				return true
			}
			ok := send(ctx, out, buf)
			buf = make([]T, 0, size) // ⚠ 不能 buf = buf[:0]：下游还持有同一个底层数组
			return ok
		}

		for {
			select {
			case v, ok := <-in:
				if !ok { // 上游结束：把剩下的不满一批的数据也发出去
					flush()
					return
				}
				buf = append(buf, v)
				if len(buf) >= size && !flush() {
					return
				}
			case <-ticker.C: // 数据稀疏时，不能让数据在 buf 里无限期等着
				if !flush() {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	raw := []string{"10", "x", "25", "3", "", "41", "7", "99"}
	nums := Map(ctx, FromSlice(ctx, raw), func(s string) int {
		n, err := strconv.Atoi(s)
		if err != nil {
			return -1
		}
		return n
	})
	valid := Filter(ctx, nums, func(n int) bool { return n >= 0 })
	for batch := range Batch(ctx, valid, 4, 50*time.Millisecond) {
		fmt.Println("写入一批:", batch)
	}
}
