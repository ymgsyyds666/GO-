package main

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

type Replica func(ctx context.Context, orderID int) (string, error)

var launchedTotal atomic.Int32 // 统计实际发出的请求数

func HedgedGet(ctx context.Context, id int, replicas []Replica, hedgeDelay time.Duration) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type res struct {
		v   string
		err error
	}
	ch := make(chan res, len(replicas))
	launched := 0
	launch := func() {
		r := replicas[launched]
		launched++ // 💡 launched 只在当前 goroutine 修改，不需要 atomic
		launchedTotal.Add(1)
		go func() {
			v, err := r(ctx, id)
			ch <- res{v, err}
		}()
	}

	launch() // 先发第一个
	timer := time.NewTimer(hedgeDelay)
	defer timer.Stop()

	var errs []error
	for received := 0; received < launched; { // 💡 已经发出去的都收到了，而且没有成功 → 结束
		select {
		case <-timer.C: // 等太久了：再发一个对冲请求
			if launched < len(replicas) {
				launch()
				timer.Reset(hedgeDelay) // 💡 Go 1.23+ 的 Reset 不会读到旧值，可以直接调用
			}
		case r := <-ch:
			received++
			if r.err == nil {
				return r.v, nil
			}
			errs = append(errs, r.err)
			if launched < len(replicas) { // 💡 报错了就不用等 delay，立刻换下一个
				launch()
				timer.Reset(hedgeDelay)
			}
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return "", errors.Join(errs...)
}

func replica(name string, d time.Duration, err error) Replica {
	return func(ctx context.Context, id int) (string, error) {
		select {
		case <-time.After(d):
			return fmt.Sprintf("order-%d@%s", id, name), err
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

func run(label string, rs []Replica) {
	launchedTotal.Store(0)
	start := time.Now()
	v, err := HedgedGet(context.Background(), 42, rs, 20*time.Millisecond)
	fmt.Printf("%-8s v=%-18s err=%v 请求数=%d 耗时<60ms=%v\n",
		label, v, err, launchedTotal.Load(), time.Since(start) < 60*time.Millisecond)
}

func main() {
	run("正常", []Replica{replica("r0", 5*time.Millisecond, nil), replica("r1", 5*time.Millisecond, nil)})
	run("r0卡顿", []Replica{replica("r0", 300*time.Millisecond, nil), replica("r1", 5*time.Millisecond, nil)})
	run("r0报错", []Replica{replica("r0", 2*time.Millisecond, errors.New("r0 down")), replica("r1", 5*time.Millisecond, nil)})
}
