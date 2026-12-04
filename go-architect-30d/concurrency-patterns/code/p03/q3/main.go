package main

import (
	"context"
	"fmt"
	"sync"
)

type Txn struct {
	AccountID int
	Amount    int64
}

type Ledger struct {
	parts []chan Txn
	books []map[int]int64 // 💡 每个分区独占一个 map，只被自己的 worker 读写
	wg    sync.WaitGroup
}

func NewLedger(ctx context.Context, n, buf int) *Ledger {
	l := &Ledger{
		parts: make([]chan Txn, n),
		books: make([]map[int]int64, n),
	}
	for i := range n {
		l.parts[i] = make(chan Txn, buf)
		l.books[i] = make(map[int]int64)
		l.wg.Add(1)
		go l.worker(ctx, i)
	}
	return l
}

func (l *Ledger) worker(ctx context.Context, i int) {
	defer l.wg.Done()
	book := l.books[i]
	for {
		select {
		case t, ok := <-l.parts[i]:
			if !ok {
				return
			}
			book[t.AccountID] += t.Amount // ⚠ 这里不加锁是安全的：这个 map 只有当前 goroutine 访问
		case <-ctx.Done():
			return
		}
	}
}

// Dispatch：同一个账户永远进入同一个分区 → 分区内部 FIFO → 同一个账户有序
func (l *Ledger) Dispatch(t Txn) {
	idx := t.AccountID % len(l.parts) // ⚠ 不能用随机数或轮询，那样同一个账户会进入不同的分区
	l.parts[idx] <- t
}

// Close：停止分发并等待所有分区处理完，返回汇总余额
func (l *Ledger) Close() map[int]int64 {
	for _, p := range l.parts {
		close(p) // 💡 Dispatcher（Ledger 自己）是所有分区 channel 的唯一写方
	}
	l.wg.Wait() // 💡 Wait 之后，读各个分区的 map 才是安全的（happens-before）
	all := make(map[int]int64)
	for _, b := range l.books {
		for acct, bal := range b {
			all[acct] = bal // 💡 分区之间不会有重复的账户，直接赋值即可
		}
	}
	return all
}

func main() {
	l := NewLedger(context.Background(), 4, 64)
	for i := range 1000 {
		acct := i % 10
		l.Dispatch(Txn{AccountID: acct, Amount: 100})
		l.Dispatch(Txn{AccountID: acct, Amount: -30})
	}
	all := l.Close()
	fmt.Println("账户数:", len(all), "acct-3 余额:", all[3]) // 10, 100 次 × 70 = 7000
}
