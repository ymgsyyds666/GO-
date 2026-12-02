package main

import (
	"fmt"
	"time"
)

func main() {
	// 1. 无缓冲 channel：同步握手
	chSync := make(chan int)

	// 2. 有缓冲 channel：容量为 2
	chBuf := make(chan int, 2)

	// 3. nil channel：声明但不 make
	var chNil chan int

	// 4. 启动生产者 goroutine
	go func() {
		time.Sleep(1 * time.Second)
		chSync <- 100
		chBuf <- 200
		chBuf <- 300
	}()

	// 5. 主协程：用 select 监听，收到 3 个值后退出
	received := 0
	for received < 3{
		select {
		case v := <-chSync:
			fmt.Println("收到同步信号:", v)
			received++
		case v := <-chBuf:
			fmt.Println("收到异步任务:", v)
			received++
		case v := <-chNil:
			// 这条分支会不会被选中？为什么？
			fmt.Println("收到 nil 信号:", v)
			received++
		case <-time.After(2 * time.Second):
			fmt.Println("超时退出")
			return
		}
	}
	//设计模式写收发
	func producer(out chan <- int){
		out <-1
	}
	func consumer(in <- chan int){
		<- int 
	}
	ch := make(chan int)
	go producer(ch)
	consumer(ch)
	fmt.Println("全部接收完毕")
}