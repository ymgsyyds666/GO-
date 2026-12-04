package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type call[V any] struct {
	wg sync.WaitGroup // 💡 Follower 在这里等待 Leader 完成
	val V
	err error
}

type Flight[V any] struct {
	mu sync.Mutex
	m  map[string]*call[V]
}

func (f *Flight[V]) Do(key string, fn func() (V, error)) (V, error) {
	f.mu.Lock()
	if f.m == nil {
		f.m = make(map[string]*call[V])
	}
	if c, ok := f.m[key]; ok {
		f.mu.Unlock() // ⚠ 先解锁，再等待！
		c.wg.Wait()
		return c.val, c.err
	}
	c := &call[V]{}
	c.wg.Add(1) // ⚠ 必须在放进 map 之前（也就是解锁之前）Add，否则 Follower 可能 Wait 一个计数为 0 的 wg，提前返回空值
	f.m[key] = c
	f.mu.Unlock()

	c.val, c.err = fn() // 💡 执行时不持有锁
	c.wg.Done()

	f.mu.Lock()
	delete(f.m, key)
	f.mu.Unlock()
	return c.val, c.err
}

var pulls atomic.Int32

func fetchFromConfigCenter(name string) (string, error) {
	pulls.Add(1)
	time.Sleep(30 * time.Millisecond)
	return "dsn: mysql://...@" + name, nil
}

func main() {
	var f Flight[string]
	var wg sync.WaitGroup
	results := make([]string, 300)
	for i := range 300 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, _ := f.Do("db.yaml", func() (string, error) { return fetchFromConfigCenter("db.yaml") })
			results[i] = v
		}()
	}
	wg.Wait()
	fmt.Println("拉取次数:", pulls.Load(), "| 结果一致:", results[0] == results[299] && results[0] != "")
}
