package main

import (
	"fmt"
	"sync"
)

// Counter 是一个并发安全的计数器
type Counter struct {
	mu    sync.Mutex
	count int
}

// 【填空 1】实现 Add 方法，让 count 增加 n
// 提示：接收者应该用值还是指针？为什么？
func (c*Counter) Add(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count+=n
	
}

// 【填空 2】实现 Get 方法，返回当前 count
func (c*Counter) Get() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func main() {
	counter := Counter{}
	
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Add(1)
		}()
	}
	
	wg.Wait()
	fmt.Println("最终计数:", counter.Get()) // 期望输出 1000
}