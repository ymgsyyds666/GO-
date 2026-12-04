package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

type Item struct {
	SKU   string
	Stock int
}

type Repo struct {
	sf    singleflight.Group // 💡 零值可用，不需要初始化
	redis sync.Map         // 模拟 Redis
	dbHit atomic.Int32
}

func (r *Repo) queryDB(ctx context.Context, tenant, sku string) (*Item, error) {
	r.dbHit.Add(1)
	select {
	case <-time.After(30 * time.Millisecond):
		return &Item{SKU: sku, Stock: 100}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (r *Repo) Get(ctx context.Context, tenant, sku string) (*Item, error) {
	key := "item:" + tenant + ":" + sku // ⚠ key 必须包含所有影响结果的参数（租户！）
	if v, ok := r.redis.Load(key); ok {
		return v.(*Item), nil
	}

	ch := r.sf.DoChan(key, func() (any, error) {
		// 💡 Leader 的 ctx 取消不能影响 DB 查询：去掉取消信号，但保留 ctx 里的值（traceID 等）
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 500*time.Millisecond)
		defer cancel()
		it, err := r.queryDB(dbCtx, tenant, sku)
		if err != nil {
			r.sf.Forget(key) // 💡 失败时 Forget：让后续请求立刻发起新的查询
			return nil, err
		}
		r.redis.Store(key, it)
		return it, nil
	})

	select {
	case res := <-ch:
		if res.Err != nil {
			return nil, res.Err
		}
		return res.Val.(*Item), nil
	case <-ctx.Done(): // 💡 我不等了，但 DB 查询会继续，结果会回填到缓存
		return nil, ctx.Err()
	}
}

func main() {
	r := &Repo{}
	var wg sync.WaitGroup
	var ok, quit atomic.Int32

	// Leader 的请求很快就被取消了（用户关掉了页面）
	leaderCtx, cancelLeader := context.WithCancel(context.Background())
	go func() { time.Sleep(5 * time.Millisecond); cancelLeader() }()
	wg.Add(1)
	go func() {
		defer wg.Done()
		if _, err := r.Get(leaderCtx, "t1", "iphone"); errors.Is(err, context.Canceled) {
			quit.Add(1)
		}
	}()
	time.Sleep(time.Millisecond)

	for range 200 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			if _, err := r.Get(ctx, "t1", "iphone"); err == nil {
				ok.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Println("DB 查询:", r.dbHit.Load(), "成功:", ok.Load(), "Leader 放弃:", quit.Load())
}
