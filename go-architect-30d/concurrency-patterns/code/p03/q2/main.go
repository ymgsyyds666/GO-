package main

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
)

type task struct {
	seq int
	src string
}

type done struct {
	seq int
	url string
}

func thumbnail(src string) string { // 模拟 CPU 密集的缩放
	x := 0
	for i := range 200000 {
		x += i % 7
	}
	_ = x
	return strings.Replace(src, ".jpg", "_200x200.jpg", 1)
}

func Thumbnails(srcs []string) []string {
	n := runtime.GOMAXPROCS(0) // 💡 CPU 密集型：并发数 = 可用的 P 数量
	tasks := make(chan task)
	results := make(chan done)

	var wg sync.WaitGroup
	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()
			for t := range tasks { // Fan-out：竞争消费
				results <- done{seq: t.seq, url: thumbnail(t.src)}
			}
		}()
	}

	go func() {
		defer close(tasks)
		for i, s := range srcs {
			tasks <- task{seq: i, src: s}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]string, len(srcs))
	for r := range results { // Fan-in：按序号放回原位置
		out[r.seq] = r.url
	}
	return out
}

func main() {
	srcs := make([]string, 9)
	for i := range srcs {
		srcs[i] = fmt.Sprintf("img%d.jpg", i)
	}
	out := Thumbnails(srcs)
	fmt.Println(out[0], out[8], len(out))
}
