package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// 模拟日志结构
type Log struct {
	Msg string
}

// 1. 生产者：使用单向 channel 限制只能发送 (知识点：单向 channel)
func producer(id int, ch chan <- Log, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 3; i++ {
		log := Log{Msg: fmt.Sprintf("Producer-%d-Log-%d", id, i)}
		
		// 2. 非阻塞发送，如果 channel 满了则丢弃 (知识点：select + default)
		select {
		case ch <- log:
			fmt.Printf("发送: %s\n", log.Msg)
		default:
			fmt.Printf("缓冲区满，丢弃: %s\n", log.Msg)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// 3. 消费者：带超时控制的批量处理 (知识点：Context 超时 + 接收)
func consumer(ctx context.Context, ch <- chan Log, wg *sync.WaitGroup) {
	defer wg.Done()
	
	batch := make([]Log, 0, 5)
	
	for {
		select {
		case log, ok := <-ch:
			if !ok { // 4. 判断 channel 是否已关闭 (知识点：操作语义表-已关闭 channel 接收)
				fmt.Println("Channel 已关闭，处理剩余日志并退出")
				if len(batch) > 0 {
					fmt.Println("最终批量落盘:", batch)
				}
				return
			}
			batch = append(batch, log)
			if len(batch) >= 5 {
				fmt.Println("批量落盘:", batch)
				batch = batch[:0]
			}
			
		case <-time.After(500 * time.Millisecond): // 5. 定时器超时 (知识点：select 超时控制)
			if len(batch) > 0 {
				fmt.Println("超时触发，批量落盘:", batch)
				batch = batch[:0]
			}
			
		case <-ctx.Done(): // 6. 监听全局取消信号 (知识点：Context 强制结束)
			fmt.Println("收到全局取消信号，消费者退出")
			return
		}
	}
}

func main() {
	// 7. 创建带缓冲的 channel (知识点：有缓冲 channel)
	logCh := make(chan Log, 5) 
	
	// 使用 Context 控制整个系统的生命周期
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var wg sync.WaitGroup

	// 启动 3 个生产者
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go producer(i, logCh, &wg)
	}

	// 启动 1 个消费者
	wg.Add(1)
	go consumer(ctx, logCh, &wg)

	// 8. 多生产者安全关闭协调 (知识点：谁发送谁关闭 + 多生产者协调)
	go func() {
		// 等待所有生产者完成
		// 注意：这里不能直接 wg.Wait()，因为 consumer 也在 wg 里
		// 实际业务中通常用单独的 WaitGroup 给生产者
		time.Sleep(2 * time.Second) // 模拟等待生产者发完
		fmt.Println("所有生产者已完成，关闭 Channel")
		close(logCh) 
	}()

	// 等待所有协程退出
	wg.Wait()
	fmt.Println("系统优雅退出")
}