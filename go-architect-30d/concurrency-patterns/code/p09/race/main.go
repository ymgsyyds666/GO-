package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Online struct {
	total  atomic.Int64 // ❌ 原来是 int64，total++ 不是原子操作（读取-修改-写入三步）
	mu     sync.Mutex
	byRoom map[string]int // 由 mu 保护
	events []string       // 由 mu 保护
}

func (o *Online) Join(room, user string) {
	o.total.Add(1)

	o.mu.Lock()
	defer o.mu.Unlock()
	o.byRoom[room]++                          // ❌ 原来没加锁：并发写 map 会直接 fatal error
	o.events = append(o.events, user+"→"+room) // ❌ 原来没加锁：并发 append 会丢数据
}

func (o *Online) Snapshot() (int64, int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.total.Load(), len(o.events)
}

func main() {
	o := &Online{byRoom: map[string]int{}}
	var wg sync.WaitGroup
	for i := range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			o.Join(fmt.Sprint("room-", i%5), fmt.Sprint("u", i))
		}()
	}
	wg.Wait()
	t, e := o.Snapshot()
	fmt.Println("total:", t, "events:", e, "room-0:", o.byRoom["room-0"]) // 1000 1000 200
}
