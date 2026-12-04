package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrClosed    = errors.New("transcoder: closed")
	ErrQueueFull = errors.New("transcoder: queue full")
)

type Video struct {
	ID   string
	Path string
}

type Transcoder struct {
	queue  chan Video
	wg     sync.WaitGroup
	ctx    context.Context
	cancel context.CancelFunc

	mu     sync.RWMutex // 💡 Submit 之间可以并发（读锁），Shutdown 要独占（写锁）
	closed bool

	ok, failed, panicked atomic.Int64
}

func NewTranscoder(workers, queueSize int) *Transcoder {
	ctx, cancel := context.WithCancel(context.Background())
	t := &Transcoder{queue: make(chan Video, queueSize), ctx: ctx, cancel: cancel}
	for i := 0; i < workers; i++ {
		t.wg.Add(1)
		go t.loop()
	}
	return t
}

func (t *Transcoder) loop() {
	defer t.wg.Done()
	for v := range t.queue {
		t.safeRun(v)
	}
}

func (t *Transcoder) safeRun(v Video) {
	defer func() {
		if r := recover(); r != nil { // ⚠ recover 只在 defer 函数里直接调用才有效
			t.panicked.Add(1)
			fmt.Printf("video %s panic: %v\n", v.ID, r)
		}
	}()
	if err := transcode(t.ctx, v); err != nil {
		t.failed.Add(1)
		return
	}
	t.ok.Add(1)
}

// TrySubmit 给 HTTP handler 用：绝不阻塞
func (t *Transcoder) TrySubmit(v Video) error {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.closed {
		return ErrClosed // ⚠ 不检查就发送：关闭后的发送会 panic
	}
	select {
	case t.queue <- v:
		return nil
	default: // 💡 select + default = 非阻塞发送
		return ErrQueueFull
	}
}

func (t *Transcoder) Shutdown(timeout time.Duration) error {
	t.mu.Lock() // 💡 写锁：等所有进行中的 TrySubmit 退出
	if t.closed {
		t.mu.Unlock()
		return ErrClosed
	}
	t.closed = true
	close(t.queue)
	t.mu.Unlock()

	done := make(chan struct{})
	go func() {
		t.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		t.cancel()
		return nil
	case <-time.After(timeout):
		t.cancel() // 💡 超时：通知还在跑的 transcode 立刻放弃
		return errors.New("transcoder: shutdown timeout")
	}
}

// transcode 模拟 ffmpeg（已实现）
func transcode(ctx context.Context, v Video) error {
	if v.Path == "" {
		var p *Video
		_ = p.Path // 模拟文件损坏导致的空指针 panic
	}
	select {
	case <-time.After(40 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func main() {
	tc := NewTranscoder(2, 3)
	accepted, rejected := 0, 0
	for i := range 10 {
		path := fmt.Sprintf("/data/v%d.mp4", i)
		if i == 1 {
			path = "" // 损坏文件
		}
		switch err := tc.TrySubmit(Video{ID: fmt.Sprint(i), Path: path}); {
		case err == nil:
			accepted++
		case errors.Is(err, ErrQueueFull):
			rejected++ // HTTP 层返回 429 Too Many Requests
		}
	}
	fmt.Println("accepted:", accepted, "rejected(429):", rejected)
	fmt.Println("shutdown:", tc.Shutdown(time.Second))
	fmt.Println("after shutdown:", tc.TrySubmit(Video{ID: "x", Path: "/a"}))
	fmt.Println("ok:", tc.ok.Load(), "failed:", tc.failed.Load(), "panicked:", tc.panicked.Load())
}
