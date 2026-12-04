package main

import (
	"fmt"
	"sync"
	"time"
)

type Job struct{ ID int }

type Result struct {
	JobID int
	Out   string
}

// worker 只能读 jobs、只能写 results（用 channel 方向在编译期约束职责）
func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs { // jobs 关闭且排空后循环结束
		time.Sleep(10 * time.Millisecond)
		results <- Result{JobID: j.ID, Out: fmt.Sprintf("worker-%d 完成 job-%d", id, j.ID)}
	}
}

func main() {
	jobs := make(chan Job, 10)
	results := make(chan Result, 10)
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1) // 💡 Add 必须在 go 之前
		go worker(i, jobs, results, &wg)
	}

	// 生产者：jobs 的唯一写方，所以由它关闭
	go func() {
		for i := 1; i <= 9; i++ {
			jobs <- Job{ID: i}
		}
		close(jobs) // 第 1 步
	}()

	// 协调者：results 有 3 个写方，等它们全部退出后才能关闭
	go func() {
		wg.Wait()      // 第 2 步
		close(results) // 第 3 步
	}()

	for r := range results { // 主 goroutine 当消费者
		fmt.Println(r.Out)
	}
}
