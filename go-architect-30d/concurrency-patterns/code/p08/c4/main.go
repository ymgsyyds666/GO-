package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
	"golang.org/x/time/rate"
)

type Msg struct {
	ID    string // 幂等键
	Phone string
	Tpl   string
	Code  string
}

type Vendor func(ctx context.Context, idemKey, phone, text string) error

type Notifier struct {
	jobs    chan Msg
	wg      sync.WaitGroup
	lim     *rate.Limiter
	sf      singleflight.Group
	vendors []Vendor
	loadTpl func(ctx context.Context, id string) (string, error)

	Sent, Failed, Panicked, TplLoads atomic.Int32
}

func NewNotifier(ctx context.Context, workers int, qps rate.Limit, vendors []Vendor,
	loadTpl func(context.Context, string) (string, error)) *Notifier {
	n := &Notifier{
		jobs:    make(chan Msg, workers*2),
		lim:     rate.NewLimiter(qps, 1),
		vendors: vendors,
		loadTpl: loadTpl,
	}
	for range workers {
		n.wg.Add(1)
		go func() {
			defer n.wg.Done()
			for m := range n.jobs {
				n.handle(ctx, m)
			}
		}()
	}
	return n
}

func (n *Notifier) handle(ctx context.Context, m Msg) {
	defer func() {
		if r := recover(); r != nil {
			n.Panicked.Add(1)
		}
	}() // 💡 每个任务一层 recover，worker 不会因为 panic 而退出

	// ① 模板加载：并发的相同模板只加载一次
	v, err, _ := n.sf.Do("tpl:"+m.Tpl, func() (any, error) {
		n.TplLoads.Add(1)
		return n.loadTpl(ctx, m.Tpl)
	})
	if err != nil {
		n.Failed.Add(1)
		return
	}
	text := fmt.Sprintf(v.(string), m.Code)

	// ② 全局限速
	if err := n.lim.Wait(ctx); err != nil {
		n.Failed.Add(1)
		return
	}

	// ③ 顺序故障转移（⚠ 不能用 First 并发发送：短信不是幂等的）
	for _, send := range n.vendors {
		vctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		err = send(vctx, m.ID, m.Phone, text) // 💡 带上幂等键，供应商可以去重
		cancel()
		if err == nil {
			n.Sent.Add(1)
			return // 💡 成功了就不要再发给下一个供应商
		}
	}
	n.Failed.Add(1)
}

func (n *Notifier) Submit(ctx context.Context, m Msg) error {
	select {
	case n.jobs <- m:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (n *Notifier) Shutdown() {
	close(n.jobs)
	n.wg.Wait() // 💡 等所有 worker 处理完队列里剩余的消息
}

func main() {
	var aliCalls atomic.Int32
	ali := func(ctx context.Context, key, phone, text string) error {
		if aliCalls.Add(1)%3 == 0 {
			return errors.New("ali: 503") // 每 3 次失败一次
		}
		return nil
	}
	tencent := func(ctx context.Context, key, phone, text string) error { return nil }
	loadTpl := func(ctx context.Context, id string) (string, error) {
		time.Sleep(20 * time.Millisecond)
		return "【商城】验证码 %s，5 分钟内有效", nil
	}

	n := NewNotifier(context.Background(), 4, 200, []Vendor{ali, tencent}, loadTpl)
	for i := range 30 {
		_ = n.Submit(context.Background(), Msg{ID: fmt.Sprint("m", i), Phone: "138...", Tpl: "login", Code: fmt.Sprint(1000 + i)})
	}
	n.Shutdown()
	fmt.Println("sent:", n.Sent.Load(), "failed:", n.Failed.Load(), "| 模板加载次数远小于 30:", n.TplLoads.Load() < 15)
}
