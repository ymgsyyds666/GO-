package main

import (
	"bytes"
	"fmt"
	"sync"
	"time"
)

// 场景：订单处理系统
// 知识点覆盖：Mutex、RWMutex、WaitGroup、Once、Pool、Map

type Order struct {
	ID     string
	Status string
	Amount float64
}

// 1. 订单缓存：读多写少，适合用 ____
var orderCache sync.Map

// 2. 订单状态锁：保护正在处理的订单，用 ____
var orderMu sync.Mutex

// 3. 配置只初始化一次
var configOnce sync.Once
var dbConfig string

func initConfig() {
	configOnce.Do(func() {
		dbConfig = "mysql://localhost:3306/orders"
		fmt.Println("配置已初始化:", dbConfig)
	})
}

// 4. 处理订单：需要互斥保护
func ProcessOrder(order *Order) {
	orderMu.Lock()
	defer orderMu.Unlock()
	order.Status = "processing"
	time.Sleep(10 * time.Millisecond)
	order.Status = "done"
}

// 5. 批量处理：等待所有 goroutine 完成
func BatchProcess(orders []*Order) {
	var wg sync.WaitGroup
	for _, o := range orders {
		wg.Add(1)
		go func(ord *Order) {
			defer wg.Done()
			ProcessOrder(ord)
		}(o)
	}
	wg.Wait()
}

// 6. 复用 Buffer：减少 GC 压力
var bufferPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

func FormatOrder(order *Order) string {
	buf := bufferPool.Get().(*bytes.Buffer)
	defer func() {
		buf.Reset()
		bufferPool.Put(buf)
	}()
	fmt.Fprintf(buf, "Order[%s] Status=%s Amount=%.2f", order.ID, order.Status, order.Amount)
	return buf.String()
}

// 7. 查询缓存：先从缓存读，没有就写入
func GetOrderCached(id string) *Order {
	if v, ok := orderCache.Load(id); ok {
		return v.(*Order)
	}
	order := &Order{ID: id, Status: "cached", Amount: 99.9}
	orderCache.Store(id, order)
	return order
}

func main() {
	// 初始化配置（多次调用也只执行一次）
	initConfig()
	initConfig()

	// 批量处理订单
	orders := []*Order{
		{ID: "A001", Amount: 100},
		{ID: "A002", Amount: 200},
		{ID: "A003", Amount: 300},
	}
	BatchProcess(orders)

	for _, o := range orders {
		fmt.Println(FormatOrder(o))
	}

	// 缓存查询
	cached := GetOrderCached("B001")
	fmt.Println("cached:", cached.ID, cached.Status)
}
