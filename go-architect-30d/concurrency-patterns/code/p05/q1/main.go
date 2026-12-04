package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

var ErrOutOfStock = errors.New("库存不足")

func checkStock(ctx context.Context, sku string) error {
	return sleepOr(ctx, 30*time.Millisecond, ErrOutOfStock)
}
func checkRisk(ctx context.Context, uid int) error {
	return sleepOr(ctx, 100*time.Millisecond, nil)
}
func couponDiscount(ctx context.Context, uid int) (int, error) {
	return 500, sleepOr(ctx, 60*time.Millisecond, nil)
}

func PreCheck(ctx context.Context, uid int, sku string) (int, error) {
	g, ctx := errgroup.WithContext(ctx) // ⚠ 新 ctx 覆盖旧 ctx，避免子任务误用外层 ctx

	var discount int // 💡 只被一个子任务写入，Wait 之后读取，不需要加锁
	g.Go(func() error {
		return checkStock(ctx, sku)
	})
	g.Go(func() error {
		return checkRisk(ctx, uid)
	})
	g.Go(func() error {
		d, err := couponDiscount(ctx, uid)
		if err != nil {
			return err
		}
		discount = d
		return nil
	})

	if err := g.Wait(); err != nil {
		return 0, fmt.Errorf("precheck: %w", err) // 💡 用 %w 包装，调用方才能 errors.Is(err, ErrOutOfStock)
	}
	return discount, nil
}

func sleepOr(ctx context.Context, d time.Duration, err error) error {
	select {
	case <-time.After(d):
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func main() {
	start := time.Now()
	d, err := PreCheck(context.Background(), 1, "SKU-1")
	fmt.Println(d, err)
	fmt.Println("是库存问题:", errors.Is(err, ErrOutOfStock))
	fmt.Println("30ms 左右就返回了(没有等风控的 100ms):", time.Since(start) < 70*time.Millisecond)
}
