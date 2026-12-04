package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
	"golang.org/x/time/rate"
)

type Row struct {
	Line  int
	SKU   string
	Price int64
}

type Item struct {
	Row
	Category string
}

type Importer struct {
	Workers  int
	Batch    int
	Lim      *rate.Limiter
	Category func(ctx context.Context, sku string) (string, error)
	Save     func(ctx context.Context, items []Item) error
}

func (im *Importer) Run(ctx context.Context, lines []string) (int64, error) {
	g, ctx := errgroup.WithContext(ctx)
	var saved atomic.Int64

	// Stage 1: 读取
	raw := make(chan string)
	g.Go(func() error {
		defer close(raw)
		for _, l := range lines {
			select {
			case raw <- l:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})

	// Stage 2: 解析 + 校验
	parsed := make(chan Row)
	g.Go(func() error {
		defer close(parsed)
		n := 0
		for l := range raw {
			n++
			f := strings.Split(l, ",")
			if len(f) != 2 {
				return fmt.Errorf("line %d: want 2 fields, got %d", n, len(f))
			}
			p, err := strconv.ParseInt(f[1], 10, 64)
			if err != nil {
				return fmt.Errorf("line %d: %w", n, err)
			}
			select {
			case parsed <- Row{Line: n, SKU: f[0], Price: p}:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})

	// Stage 3: Fan-out 富化（瓶颈段）
	enriched := make(chan Item)
	var wg sync.WaitGroup // 💡 errgroup 等的是"所有 stage"，这里还需要单独等"这一组 worker"
	for range im.Workers {
		wg.Add(1)
		g.Go(func() error {
			defer wg.Done()
			for r := range parsed { // 💡 竞争消费
				if err := im.Lim.Wait(ctx); err != nil { // 出口限流：排队等待令牌
					return err
				}
				cat, err := im.Category(ctx, r.SKU)
				if err != nil {
					return fmt.Errorf("line %d category: %w", r.Line, err)
				}
				select {
				case enriched <- Item{Row: r, Category: cat}:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			return nil
		})
	}
	// Fan-in 协调者：所有 enrich worker 结束后关闭 enriched
	g.Go(func() error {
		wg.Wait()
		close(enriched) // ⚠ 不能由某个 worker 来关闭：其他 worker 可能还在写
		return nil
	})

	// Stage 4: 攒批写库（Sink）
	g.Go(func() error {
		buf := make([]Item, 0, im.Batch)
		for it := range enriched {
			buf = append(buf, it)
			if len(buf) == im.Batch {
				if err := im.Save(ctx, buf); err != nil {
					return err
				}
				saved.Add(int64(len(buf)))
				buf = make([]Item, 0, im.Batch)
			}
		}
		if len(buf) > 0 { // 💡 别忘了最后不满一批的数据
			if err := im.Save(ctx, buf); err != nil {
				return err
			}
			saved.Add(int64(len(buf)))
		}
		return nil
	})

	err := g.Wait()
	return saved.Load(), err
}

func main() {
	im := &Importer{
		Workers: 4,
		Batch:   10,
		Lim:     rate.NewLimiter(500, 20),
		Category: func(ctx context.Context, sku string) (string, error) {
			select {
			case <-time.After(5 * time.Millisecond):
				return "手机", nil
			case <-ctx.Done():
				return "", ctx.Err()
			}
		},
		Save: func(ctx context.Context, items []Item) error { return nil },
	}

	good := make([]string, 95)
	for i := range good {
		good[i] = fmt.Sprintf("SKU%03d,%d", i, 100+i)
	}
	n, err := im.Run(context.Background(), good)
	fmt.Println("case1 saved:", n, "err:", err)

	bad := append(append([]string{}, good[:50]...), "SKU-X,abc")
	bad = append(bad, good[50:]...)
	n, err = im.Run(context.Background(), bad)
	fmt.Println("case2 saved<95:", n < 95, "err:", err)
}
