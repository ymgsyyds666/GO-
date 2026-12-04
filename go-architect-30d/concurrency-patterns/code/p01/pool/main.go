package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrClosed    = errors.New("pool: closed")
	ErrQueueFull = errors.New("pool: queue full")
)

// Handler 是 Pool 依赖的唯一抽象（依赖倒置）
type Handler[T any] func(ctx context.Context, task T) error

type Stats struct {
	Submitted, Done, Failed, Panicked int64
	Queued                            int
}

type Pool[T any] struct {
	handler Handler[T]
	tasks   chan T

	ctx    context.Context // 生命周期 ctx：Shutdown 超时后取消
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu     sync.RWMutex // 保护 closed，以及"检查 closed + 发送"这两步的原子性
	closed bool

	submitted, done, failed, panicked atomic.Int64
}

func New[T any](workers, queueSize int, h Handler[T]) *Pool[T] {
	if workers <= 0 || queueSize < 0 {
		panic("pool: invalid size")
	}
	ctx, cancel := context.WithCancel(context.Background())
	p := &Pool[T]{
		handler: h,
		tasks:   make(chan T, queueSize),
		ctx:     ctx,
		cancel:  cancel,
	}
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go p.worker()
	}
	return p
}

func (p *Pool[T]) worker() {
	defer p.wg.Done()
	for task := range p.tasks {
		p.run(task)
	}
}

// run 把单个任务包起来：panic 只影响这一个任务，worker 继续工作
func (p *Pool[T]) run(task T) {
	defer func() {
		if r := recover(); r != nil {
			p.panicked.Add(1)
			log.Printf("pool: task panic: %v\n%s", r, debug.Stack())
		}
	}()
	if err := p.handler(p.ctx, task); err != nil {
		p.failed.Add(1)
		log.Printf("pool: task failed: %v", err)
		return
	}
	p.done.Add(1)
}

// Submit 阻塞提交：队列满时等待，直到有空位、ctx 取消或 Pool 关闭
func (p *Pool[T]) Submit(ctx context.Context, task T) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.closed {
		return ErrClosed
	}
	select {
	case p.tasks <- task:
		p.submitted.Add(1)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// TrySubmit 非阻塞提交：队列满了立即拒绝（适合 HTTP 入口，返回 429）
func (p *Pool[T]) TrySubmit(task T) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.closed {
		return ErrClosed
	}
	select {
	case p.tasks <- task:
		p.submitted.Add(1)
		return nil
	default:
		return ErrQueueFull
	}
}

// Shutdown 优雅停机：停止接收 → 处理完队列里的任务 → 超时则强制取消
func (p *Pool[T]) Shutdown(ctx context.Context) error {
	p.mu.Lock() // 等待所有正在进行的 Submit 结束，之后不会再有发送
	if p.closed {
		p.mu.Unlock()
		return ErrClosed
	}
	p.closed = true
	close(p.tasks) // 此时已经没有任何发送方，关闭是安全的
	p.mu.Unlock()

	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		p.cancel()
		return nil
	case <-ctx.Done():
		p.cancel() // 通知还在执行的 handler：别干了，尽快返回
		return fmt.Errorf("pool: shutdown timeout: %w", ctx.Err())
	}
}

func (p *Pool[T]) Stats() Stats {
	return Stats{
		Submitted: p.submitted.Load(),
		Done:      p.done.Load(),
		Failed:    p.failed.Load(),
		Panicked:  p.panicked.Load(),
		Queued:    len(p.tasks),
	}
}

// ---------------- 使用示例：异步发送邮件 ----------------

type Email struct {
	To      string
	Subject string
}

func sendEmail(ctx context.Context, e Email) error {
	if e.To == "panic@x.com" {
		panic("smtp client nil pointer")
	}
	select {
	case <-time.After(30 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}
	if e.To == "bad@x.com" {
		return errors.New("550 mailbox unavailable")
	}
	return nil
}

func main() {
	pool := New(3, 4, sendEmail)

	addrs := []string{"a@x.com", "b@x.com", "bad@x.com", "panic@x.com", "c@x.com", "d@x.com"}
	for _, to := range addrs {
		if err := pool.Submit(context.Background(), Email{To: to, Subject: "订单已发货"}); err != nil {
			fmt.Println("submit:", err)
		}
	}
	// 瞬间塞 20 个，演示背压：一部分会被拒绝
	rejected := 0
	for i := range 20 {
		if err := pool.TrySubmit(Email{To: fmt.Sprintf("u%d@x.com", i)}); errors.Is(err, ErrQueueFull) {
			rejected++
		}
	}
	fmt.Println("TrySubmit 被拒绝:", rejected)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := pool.Shutdown(ctx); err != nil {
		fmt.Println(err)
	}
	fmt.Println("关闭后提交:", pool.Submit(context.Background(), Email{To: "late@x.com"}))
	fmt.Printf("%+v\n", pool.Stats())
}
