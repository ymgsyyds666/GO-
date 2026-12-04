package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/sync/errgroup"
)

type Txn struct {
	ID     string
	Amount int64 // 金额单位：分。⚠ 金额不要用 float64
}

func Reconcile(ctx context.Context, lines []string, save func(context.Context, Txn) error) (int, error) {
	g, ctx := errgroup.WithContext(ctx) // 💡 用派生出来的 ctx 覆盖外层 ctx，后续所有 stage 都用它

	// Stage 1：读取
	rawCh := make(chan string)
	g.Go(func() error {
		defer close(rawCh)
		for _, l := range lines {
			select {
			case rawCh <- l:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})

	// Stage 2：解析。遇到坏行直接返回 error → 整条线被取消
	txnCh := make(chan Txn)
	g.Go(func() error {
		defer close(txnCh)
		for l := range rawCh {
			parts := strings.Split(l, ",")
			if len(parts) != 2 {
				return fmt.Errorf("bad line %q", l)
			}
			amt, err := strconv.ParseInt(parts[1], 10, 64)
			if err != nil {
				return fmt.Errorf("parse amount %q: %w", l, err) // 💡 %w 保留错误链，方便 errors.Is/As
			}
			select {
			case txnCh <- Txn{ID: parts[0], Amount: amt}:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})

	// Stage 3：写库（Sink）
	saved := 0
	g.Go(func() error {
		for t := range txnCh {
			if err := save(ctx, t); err != nil {
				return err
			}
			saved++ // 💡 只有这一个 goroutine 写 saved；在 g.Wait() 之后读是安全的
		}
		return nil
	})

	err := g.Wait() // 等所有 stage 结束，返回第一个非 nil 的 error
	return saved, err
}

func main() {
	save := func(ctx context.Context, t Txn) error {
		if t.ID == "T-boom" {
			return errors.New("db: connection reset")
		}
		return nil
	}

	n, err := Reconcile(context.Background(), []string{"T1,100", "T2,250", "T3,999"}, save)
	fmt.Println("case1 saved:", n, "err:", err)

	n, err = Reconcile(context.Background(), []string{"T1,100", "T2,oops", "T3,5"}, save)
	fmt.Println("case2 saved:", n, "err:", err)

	n, err = Reconcile(context.Background(), []string{"T1,100", "T-boom,1", "T3,5"}, save)
	fmt.Println("case3 saved:", n, "err:", err)
}
