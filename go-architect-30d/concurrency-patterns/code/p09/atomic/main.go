package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Config struct {
	Version int
	Routes  map[string]string // ⚠ 发布之后不允许再修改：只读快照
}

type Store struct {
	cur atomic.Pointer[Config]
}

func (s *Store) Get() *Config { return s.cur.Load() } // 💡 读操作：一次原子读取，没有锁

// Update 只接受更新的版本。并发推送时用 CAS 保证不会出现"旧版本覆盖新版本"
func (s *Store) Update(next *Config) bool {
	for {
		old := s.cur.Load()
		if old != nil && next.Version <= old.Version {
			return false
		}
		if s.cur.CompareAndSwap(old, next) { // 💡 只有在 cur 仍然是 old 时才替换
			return true
		}
		// CAS 失败：说明在这期间别人更新过了，重新读取后再比较一次
	}
}

// WithRoute 写时复制：基于当前配置生成一个新版本，绝不修改旧对象
func WithRoute(old *Config, path, upstream string) *Config {
	routes := make(map[string]string, len(old.Routes)+1)
	for k, v := range old.Routes {
		routes[k] = v // 💡 深拷贝 map：旧对象可能正在被成千上万个读者使用
	}
	routes[path] = upstream
	return &Config{Version: old.Version + 1, Routes: routes}
}

func main() {
	var s Store
	s.Update(&Config{Version: 1, Routes: map[string]string{"/api": "svc-a"}})

	var wg sync.WaitGroup
	var reads atomic.Int64
	for range 8 { // 读者
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10000 {
				c := s.Get()
				_ = c.Routes["/api"] // 💡 拿到的是一个完整的快照
				reads.Add(1)
			}
		}()
	}
	// 并发推送多个版本（乱序到达）
	for _, v := range []int{5, 3, 4, 2} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Update(&Config{Version: v, Routes: map[string]string{"/api": fmt.Sprint("svc-v", v)}})
		}()
	}
	wg.Wait()
	s.Update(WithRoute(s.Get(), "/pay", "svc-pay"))
	c := s.Get()
	fmt.Println("version:", c.Version, "routes:", len(c.Routes), "reads:", reads.Load()) // version: 6 routes: 2
}
