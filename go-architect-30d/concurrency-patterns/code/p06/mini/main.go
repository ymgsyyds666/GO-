package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type call struct {
	wg   sync.WaitGroup
	val  any
	err  error
	dups int
}

type Group struct {
	mu sync.Mutex
	m  map[string]*call // 懒初始化：零值 Group 就能直接用
}

func (g *Group) Do(key string, fn func() (any, error)) (v any, err error, shared bool) {
	g.mu.Lock()
	if g.m == nil {
		g.m = make(map[string]*call)
	}
	if c, ok := g.m[key]; ok { // 已经有人在执行：成为 Follower
		c.dups++
		g.mu.Unlock() // ⚠ 必须先解锁再 Wait，否则 Leader 无法拿锁删除 key → 死锁
		c.wg.Wait()
		return c.val, c.err, true
	}
	c := new(call) // 成为 Leader
	c.wg.Add(1)
	g.m[key] = c
	g.mu.Unlock() // 💡 执行 fn 时不持有锁，不同 key 之间互不阻塞

	c.val, c.err = fn()
	c.wg.Done() // 唤醒所有 Follower

	g.mu.Lock()
	delete(g.m, key) // 调用结束就删除：下一个请求会重新执行
	g.mu.Unlock()
	return c.val, c.err, c.dups > 0
}

func main() {
	var g Group
	var dbHits atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			g.Do("sku:1", func() (any, error) {
				dbHits.Add(1)
				time.Sleep(50 * time.Millisecond)
				return "iPhone 16", nil
			})
		}()
	}
	wg.Wait()
	fmt.Println("100 个并发请求，DB 实际查询次数:", dbHits.Load())
}
