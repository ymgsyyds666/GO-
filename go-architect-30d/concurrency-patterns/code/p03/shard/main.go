package main

import (
	"fmt"
	"hash/fnv"
	"sync"
)

type Entry struct {
	Account string
	Seq     int
	Delta   int
}

func shardOf(key string, n int) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32() % uint32(n))
}

func main() {
	const N = 4
	ins := make([]chan Entry, N)
	balances := make([]map[string]int, N) // 💡 每个分区一个 map，只被自己的 worker 访问 → 无需加锁
	var wg sync.WaitGroup
	for i := range N {
		ins[i] = make(chan Entry, 16)
		balances[i] = map[string]int{}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			last := map[string]int{}
			for e := range ins[i] {
				if e.Seq <= last[e.Account] {
					panic("乱序！") // 同一个分区内是 FIFO，不会发生
				}
				last[e.Account] = e.Seq
				balances[i][e.Account] += e.Delta
			}
		}(i)
	}

	// Dispatcher：按账户哈希分发
	accts := []string{"alice", "bob", "carol", "dave", "eve"}
	for seq := 1; seq <= 100; seq++ {
		a := accts[seq%len(accts)]
		ins[shardOf(a, N)] <- Entry{Account: a, Seq: seq, Delta: seq}
	}
	for _, c := range ins {
		close(c) // Dispatcher 是所有 ins 的唯一写方
	}
	wg.Wait()

	total := 0
	for _, m := range balances {
		for _, v := range m {
			total += v
		}
	}
	fmt.Println("total:", total) // 1+2+...+100 = 5050
}
