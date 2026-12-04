package main

import (
	"context"
	"fmt"
	"time"
)

type Event struct {
	UID    int
	Action string
}

func batchEvents(ctx context.Context, in <-chan Event, size int, maxWait time.Duration) <-chan []Event {
	out := make(chan []Event)
	go func() {
		defer close(out)
		buf := make([]Event, 0, size)
		ticker := time.NewTicker(maxWait) // ⚠ 不要在循环里用 time.After：每来一条数据计时就重新开始
		defer ticker.Stop()

		flush := func() bool {
			if len(buf) == 0 {
				return true // 💡 空批次不要发，避免产生大量空的写入请求
			}
			select {
			case out <- buf:
			case <-ctx.Done():
				return false
			}
			buf = make([]Event, 0, size) // ⚠ 不能写 buf[:0]，下游还在使用这块内存
			return true
		}

		for {
			select {
			case e, ok := <-in:
				if !ok {
					flush() // 💡 上游结束：发出最后不满一批的数据
					return
				}
				buf = append(buf, e)
				if len(buf) >= size && !flush() {
					return
				}
			case <-ticker.C:
				if !flush() {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	events := make(chan Event)
	go func() {
		defer close(events)
		for i := 1; i <= 7; i++ { // 前 7 条快速到达
			events <- Event{UID: i, Action: "click"}
		}
		time.Sleep(300 * time.Millisecond) // 流量低谷：等待时间超过 maxWait
		events <- Event{UID: 8, Action: "pay"}
	}()

	for batch := range batchEvents(ctx, events, 3, 200*time.Millisecond) {
		uids := make([]int, 0, len(batch))
		for _, e := range batch {
			uids = append(uids, e.UID)
		}
		fmt.Println("INSERT batch:", uids)
	}
}
