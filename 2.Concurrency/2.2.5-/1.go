package main

import (
	"fmt"
	"sync"
	"time"
)

var (
	mu      sync.Mutex
	balance int
)
//自动触发饥饿模式
func Deposit(amount int) {
	mu.Lock()
	defer mu.Unlock()
	// 模拟一些耗时操作，增加竞争概率
	time.Sleep(1 * time.Millisecond)
	balance += amount
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			Deposit(100)
		}()
	}
	wg.Wait()
	fmt.Printf("最终余额: %d\n", balance)
}