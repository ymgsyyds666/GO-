package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type TrackStatus struct {
	No     string
	Status string
}

type job struct {
	idx int // 💡 带上下标，结果才能放回原位置
	no  string
}

func queryCarrier(ctx context.Context, no string) (string, error) {
	d := 10 * time.Millisecond
	if no[len(no)-1] == '9' {
		d = 200 * time.Millisecond // 模拟卡住的请求
	}
	select {
	case <-time.After(d):
		return "运输中", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func BatchTrack(ctx context.Context, nos []string, workers int) ([]TrackStatus, int64, int64) {
	out := make([]TrackStatus, len(nos)) // 💡 预分配：每个 worker 只写自己的下标，无需加锁
	var okCnt, timeoutCnt atomic.Int64

	jobs := make(chan job)
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for j := range jobs {
				// ⚠ 不要在 for 循环里写 defer cancel()：defer 要等函数返回才执行，cancel 会堆积到最后
				jctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
				st, err := queryCarrier(jctx, j.no)
				cancel() // 💡 用完立刻释放定时器
				if err != nil {
					st = "查询超时"
					timeoutCnt.Add(1)
				} else {
					okCnt.Add(1)
				}
				out[j.idx] = TrackStatus{No: j.no, Status: st}
			}
		}()
	}

	for i, no := range nos {
		jobs <- job{idx: i, no: no}
	}
	close(jobs)
	wg.Wait() // 💡 这里没有 results channel，所以可以直接在主 goroutine 等待
	return out, okCnt.Load(), timeoutCnt.Load()
}

func main() {
	nos := []string{"SF001", "SF002", "SF009", "YT104", "YT105", "ZT119", "ZT200"}
	start := time.Now()
	res, ok, to := BatchTrack(context.Background(), nos, 3)
	for _, r := range res {
		fmt.Println(r.No, r.Status)
	}
	fmt.Printf("ok=%d timeout=%d 耗时<150ms=%v\n", ok, to, time.Since(start) < 150*time.Millisecond)
}
