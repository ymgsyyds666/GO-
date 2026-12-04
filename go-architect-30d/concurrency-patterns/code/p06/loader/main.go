package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

type Product struct {
	ID    int
	Name  string
	Price int64
}

type Loader struct {
	sf    singleflight.Group
	mu    sync.RWMutex
	cache map[string]*Product // 简化版的本地缓存（生产中是 Redis + 过期时间）
	db    func(ctx context.Context, id int) (*Product, error)
}

func (l *Loader) Get(ctx context.Context, id int) (*Product, error) {
	key := fmt.Sprintf("product:%d", id)

	l.mu.RLock()
	p, ok := l.cache[key]
	l.mu.RUnlock()
	if ok {
		return p, nil // 1. 缓存命中
	}

	// 2. 缓存未命中：同一个 key 只有一个请求会去查 DB
	ch := l.sf.DoChan(key, func() (any, error) {
		// 💡 和调用方的 ctx 解耦：Leader 的请求取消了，不应该影响其他等待者
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		p, err := l.db(dbCtx, id)
		if err != nil {
			return nil, err
		}
		l.mu.Lock()
		l.cache[key] = p // 回填缓存
		l.mu.Unlock()
		return p, nil
	})

	// 3. 每个调用方都有自己的超时
	select {
	case r := <-ch:
		if r.Err != nil {
			return nil, r.Err
		}
		return r.Val.(*Product), nil
	case <-ctx.Done():
		return nil, ctx.Err() // 我不等了，但其他人照样能拿到结果
	}
}

func main() {
	var hits atomic.Int32
	l := &Loader{
		cache: map[string]*Product{},
		db: func(ctx context.Context, id int) (*Product, error) {
			hits.Add(1)
			select {
			case <-time.After(40 * time.Millisecond):
				return &Product{ID: id, Name: "iPhone 16", Price: 599900}, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		},
	}

	var wg sync.WaitGroup
	var ok, timeout atomic.Int32
	for i := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d := 200 * time.Millisecond
			if i%10 == 0 {
				d = 10 * time.Millisecond // 一部分调用方很急，10ms 就放弃
			}
			ctx, cancel := context.WithTimeout(context.Background(), d)
			defer cancel()
			if _, err := l.Get(ctx, 1); err != nil {
				timeout.Add(1)
			} else {
				ok.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Println("DB 查询次数:", hits.Load(), "成功:", ok.Load(), "提前放弃:", timeout.Load())
	_, _ = l.Get(context.Background(), 1)
	fmt.Println("再次查询（缓存命中），DB 查询次数仍为:", hits.Load())
}
