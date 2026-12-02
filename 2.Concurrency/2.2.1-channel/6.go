package main

import (
	"context"
	"fmt"
	"runtime/debug"
	"sync"
	"time"
)

type Task struct {
	ID   int
	Data string
}

func processTask(t Task) {
	if t.ID == 5 {
		panic(fmt.Sprintf("任务 %d 处理失败：数据异常", t.ID))
	}
	fmt.Printf("处理任务: %d\n", t.ID)
}

func StartTaskService() {
	taskCh := make(chan Task)
	var wg sync.WaitGroup

	// 【填空 1：防 Context 泄漏】
	// 提示：WithTimeout 会返回一个 cancel 函数，必须接住它，并立刻用 defer 调用
	ctx,cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. 启动 3 个工作协程 (Worker)
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			
			// 【填空 2：防一崩全崩】
			// 提示：用 defer 包裹一个匿名函数，里面调用 recover() 捕获 panic 并打印堆栈
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("Worker-%d 捕获到 panic: %v\n堆栈:\n%s\n", workerID, r, debug.Stack())
				}
			}()

			for task := range taskCh {
				processTask(task) 
			}
		}(i)
	}

	// 2. 启动任务生产者 (Producer)
	wg.Add(1)
	go func() {
		defer wg.Done()
		
		// 【填空 3：防接收阻塞泄漏】
		// 提示：生产者发完数据后，必须关闭 channel，告诉 Worker 没数据了
		defer close(taskCh)

		for i := 1; i <= 10; i++ {
			task := Task{ID: i, Data: fmt.Sprintf("data-%d", i)}
			
			// 【填空 4：防发送阻塞泄漏】
			// 提示：用 select 包裹发送操作，加上 ctx.Done() 作为逃生通道
			select {
			case taskCh <- task:
				fmt.Printf("生产任务: %d\n", i)
			case <- ctx.Done():
				fmt.Println("生产者超时或取消，停止生产")
				return
			}
			
			time.Sleep(100 * time.Millisecond) 
		}
	}()

	// 3. 启动监控协程 (Monitor)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				fmt.Println("监控协程退出")
				return
			default:
				fmt.Println("监控运行中...")
				time.Sleep(500 * time.Millisecond)
			}
		}
	}()

	wg.Wait()
	fmt.Println("任务服务优雅结束")
}

func main() {
	StartTaskService()
}