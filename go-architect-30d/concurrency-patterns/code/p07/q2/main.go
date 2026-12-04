package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type entry struct {
	lim      *rate.Limiter
	lastSeen time.Time
}

type KeyLimiter struct {
	mu    sync.Mutex
	m     map[string]*entry
	r     rate.Limit
	burst int
	ttl   time.Duration
}

func NewKeyLimiter(r rate.Limit, burst int, ttl time.Duration) *KeyLimiter {
	return &KeyLimiter{m: make(map[string]*entry), r: r, burst: burst, ttl: ttl}
}

func (k *KeyLimiter) get(key string) *rate.Limiter {
	k.mu.Lock()
	defer k.mu.Unlock()
	e, ok := k.m[key]
	if !ok {
		e = &entry{lim: rate.NewLimiter(k.r, k.burst)} // 💡 第一次见到这个 key 才创建
		k.m[key] = e
	}
	e.lastSeen = time.Now()
	return e.lim
}

// Cleanup 由后台定时调用，删除长时间不活跃的 key
func (k *KeyLimiter) Cleanup() int {
	k.mu.Lock()
	defer k.mu.Unlock()
	n := 0
	for key, e := range k.m {
		if time.Since(e.lastSeen) > k.ttl {
			delete(k.m, key) // 💡 在 range 中删除 map 元素在 Go 里是安全的
			n++
		}
	}
	return n
}

func (k *KeyLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key")
		if key == "" {
			http.Error(w, "missing api key", http.StatusUnauthorized)
			return
		}
		if !k.get(key).Allow() { // 💡 入口限流用 Allow：直接拒绝，不让请求排队占用连接
			w.Header().Set("Retry-After", "1")
			http.Error(w, "rate limited", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	kl := NewKeyLimiter(5, 10, 10*time.Minute)
	h := kl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	hit := func(key string, n int) (ok, limited int) {
		for range n {
			req := httptest.NewRequest("GET", "/v1/ocr", nil)
			req.Header.Set("X-API-Key", key)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code == 200 {
				ok++
			} else if rec.Code == 429 {
				limited++
			}
		}
		return
	}
	ok, lim := hit("dev-A", 15)
	fmt.Println("dev-A 瞬间 15 次: ok", ok, "429", lim) // ok 10, 429 5
	ok, lim = hit("dev-B", 3)
	fmt.Println("dev-B 互不影响: ok", ok, "429", lim) // ok 3

	kl.ttl = 0 // 演示：把 ttl 设为 0，所有 key 都会被清理
	time.Sleep(time.Millisecond)
	fmt.Println("清理掉的 key 数:", kl.Cleanup())
}
