package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

type Token struct {
	Value     string
	ExpiresAt time.Time
}

type TokenSource struct {
	mu      sync.RWMutex // 💡 读远多于写
	tok     Token
	sf      singleflight.Group
	refresh func() (Token, error)
}

func (s *TokenSource) Get() (string, error) {
	s.mu.RLock()
	t := s.tok
	s.mu.RUnlock()
	if time.Now().Before(t.ExpiresAt) {
		return t.Value, nil // 快速路径：token 仍然有效
	}

	v, err, _ := s.sf.Do("token", func() (any, error) {
		// 💡 双重检查：可能在我等待的时候，上一轮的 Leader 已经刷新完了
		s.mu.RLock()
		cur := s.tok
		s.mu.RUnlock()
		if time.Now().Before(cur.ExpiresAt) {
			return cur, nil
		}
		nt, err := s.refresh()
		if err != nil {
			return nil, err
		}
		s.mu.Lock()
		s.tok = nt
		s.mu.Unlock()
		return nt, nil
	})
	if err != nil {
		return "", err
	}
	return v.(Token).Value, nil
}

func main() {
	var refreshes atomic.Int32
	s := &TokenSource{
		tok: Token{Value: "old", ExpiresAt: time.Now().Add(-time.Second)}, // 已过期
		refresh: func() (Token, error) {
			n := refreshes.Add(1)
			time.Sleep(20 * time.Millisecond) // 调用 OAuth 服务器
			return Token{Value: fmt.Sprintf("tok-%d", n), ExpiresAt: time.Now().Add(2 * time.Hour)}, nil
		},
	}

	var wg sync.WaitGroup
	got := make([]string, 50)
	for i := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], _ = s.Get()
		}()
	}
	wg.Wait()
	same := true
	for _, g := range got {
		same = same && g == got[0]
	}
	fmt.Println("刷新次数:", refreshes.Load(), "所有 goroutine 拿到同一个 token:", same, got[0])
}
