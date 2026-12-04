package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/singleflight"
	"golang.org/x/time/rate"
)

type Product struct {
	ID    int
	Title string
}

type Detail struct {
	Product  *Product
	Price    int64
	Stock    int
	Reviews  []string
	Degraded []string
}

type Deps struct {
	LoadProduct   func(ctx context.Context, id int) (*Product, error)
	PriceReplicas []func(ctx context.Context, id int) (int64, error)
	Stock         func(ctx context.Context, id int) (int, error)
	Reviews       func(ctx context.Context, id int) ([]string, error)
}

type Service struct {
	deps Deps
	lim  *rate.Limiter
	sf   singleflight.Group
}

// ---------- L3: First（来自第 04 章）----------
func first[T any](ctx context.Context, id int, fns []func(context.Context, int) (T, error)) (T, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type res struct {
		v   T
		err error
	}
	ch := make(chan res, len(fns)) // ⚠ 缓冲不够 → 失败者泄漏
	for _, f := range fns {
		go func() { v, err := f(ctx, id); ch <- res{v, err} }()
	}
	var errs []error
	for range fns {
		r := <-ch
		if r.err == nil {
			return r.v, nil
		}
		errs = append(errs, r.err)
	}
	var zero T
	return zero, errors.Join(errs...)
}

// ---------- L2: Singleflight（来自第 06 章）----------
func (s *Service) product(ctx context.Context, id int) (*Product, error) {
	ch := s.sf.DoChan(fmt.Sprintf("product:%d", id), func() (any, error) {
		c, cancel := context.WithTimeout(context.WithoutCancel(ctx), 300*time.Millisecond)
		defer cancel()
		return s.deps.LoadProduct(c, id)
	})
	select {
	case r := <-ch:
		if r.Err != nil {
			return nil, r.Err
		}
		return r.Val.(*Product), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// ---------- L3: 编排 ----------
func (s *Service) Get(ctx context.Context, id int) (*Detail, error) {
	ctx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()

	d := &Detail{}
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		p, err := s.product(ctx, id)
		d.Product = p // 💡 不同 goroutine 写不同字段，不构成数据竞争
		return err
	})
	g.Go(func() error {
		p, err := first(ctx, id, s.deps.PriceReplicas)
		d.Price = p
		return err
	})
	g.Go(func() error {
		n, err := s.deps.Stock(ctx, id)
		d.Stock = n
		return err
	})

	var reviewErr error
	g.Go(func() error {
		rctx, rcancel := context.WithTimeout(ctx, 50*time.Millisecond) // 💡 可选依赖：更短的独立超时
		defer rcancel()
		rv, err := s.deps.Reviews(rctx, id)
		if err != nil {
			reviewErr = err
			return nil // ⚠ 可选依赖失败不能返回 err，否则整组会被取消
		}
		d.Reviews = rv
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}
	if reviewErr != nil {
		d.Degraded = append(d.Degraded, "reviews")
	}
	return d, nil
}

// ---------- L1: 入口限流 ----------
func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !s.lim.Allow() {
		http.Error(w, "busy", http.StatusTooManyRequests)
		return
	}
	d, err := s.Get(r.Context(), 42)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	fmt.Fprintf(w, "%s price=%d stock=%d degraded=%v", d.Product.Title, d.Price, d.Stock, d.Degraded)
}

// ---------- 模拟依赖 ----------
func after[T any](ctx context.Context, d time.Duration, v T, err error) (T, error) {
	select {
	case <-time.After(d):
		return v, err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}

func main() {
	var dbHits atomic.Int32
	s := &Service{
		lim: rate.NewLimiter(100, 30),
		deps: Deps{
			LoadProduct: func(ctx context.Context, id int) (*Product, error) {
				dbHits.Add(1)
				return after(ctx, 30*time.Millisecond, &Product{ID: id, Title: "iPhone 16"}, nil)
			},
			PriceReplicas: []func(context.Context, int) (int64, error){
				func(ctx context.Context, id int) (int64, error) { return after(ctx, 150*time.Millisecond, int64(599900), nil) }, // 长尾
				func(ctx context.Context, id int) (int64, error) { return after(ctx, 10*time.Millisecond, int64(599900), nil) },
			},
			Stock: func(ctx context.Context, id int) (int, error) { return after(ctx, 20*time.Millisecond, 88, nil) },
			Reviews: func(ctx context.Context, id int) ([]string, error) {
				return after(ctx, 500*time.Millisecond, []string{"好"}, nil) // 评论服务很慢
			},
		},
	}

	var wg sync.WaitGroup
	var ok, limited atomic.Int32
	var sample atomic.Value
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, httptest.NewRequest("GET", "/item/42", nil))
			switch rec.Code {
			case 200:
				ok.Add(1)
				sample.Store(rec.Body.String())
			case 429:
				limited.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Println("200:", ok.Load(), "429:", limited.Load(), "DB 查询次数:", dbHits.Load())
	fmt.Println(sample.Load())
}
