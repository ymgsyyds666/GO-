package main

import (
	"errors"
	"fmt"
	"time"
)

// 1. 定义统一的函数签名（相当于 C++ 的接口或 typedef）
type Handler func(msg string) string

// 2. 中间件类型：接收一个 Handler，返回一个新的 Handler
type Middleware func(Handler) Handler

// --- 中间件 A：日志中间件 ---
func WithLogging(next Handler) Handler {
	return func(msg string) string {
		fmt.Printf("[LOG] 收到请求: %s\n", msg)
		res := next(msg)
		fmt.Printf("[LOG] 返回结果: %s\n", res)
		return res
	}
}

// --- 中间件 B：异常恢复中间件 ---
func WithRecovery(next Handler) Handler {
	return func(msg string) string {
		if r:=recover();r!=nil{
			fmt.Printf("[RECOVERY] 捕获到异常: %v\n", r)
		}
		// 【填空 1】在这里写一个 defer 匿名函数
		// 要求：调用 recover()，如果捕获到 panic，就返回 "服务器内部错误: xxx"
		// 提示：利用 defer + recover 防止程序崩溃
		defer func() {
			if r := recover(); r != nil {
				// 在这里处理 panic
			}
		}()
		
		return next(msg)
	}
}

// --- 核心逻辑：中间件链组装 ---
func Chain(middlewares ...Middleware) Middleware {
	return func(final Handler) Handler {
		// 【填空 2】在这里倒序遍历 middlewares
		// 要求：将 final 一层层包裹起来
		// 提示：从后往前遍历，每次把当前的 handler 传给中间件，得到新的 handler
		// 例如：handler = middlewares[i](handler)
		//倒叙循环
		for i := len(middlewares)-1; i >= 0; i--{
			final=middlewares[i](final)
		}
		//递归
		// 递归终止条件：没有中间件了，直接返回 final
    // if len(middlewares) == 0 {
    //     return func(h Handler) Handler { return h }
    // }

    // // 递归逻辑：
    // // 取出第一个中间件 A，剩下的 [B, C] 递归处理
    // return func(final Handler) Handler {
    //     // 先递归处理剩下的 [B, C]，得到 B(C(final))
    //     rest := Chain(middlewares[1:]...)(final)
    //     // 再用 A 包一层，得到 A(B(C(final)))
    //     return middlewares[0](rest)
    // }
		return final
	}
}

func main() {
	// 模拟一个会 panic 的业务逻辑
	businessHandler := func(msg string) string {
		if msg == "bad" {
			panic(errors.New("参数错误"))
		}
		return "处理成功: " + msg
	}

	// 组装中间件：先执行 Recovery，再执行 Logging，最后执行业务逻辑
	// 相当于 C++ 里的 new LoggingHandler(new RecoveryHandler(business))
	myChain := Chain(WithRecovery, WithLogging)
	finalHandler := myChain(businessHandler)

	// 测试 1：正常流程
	fmt.Println("--- 测试正常流程 ---")
	fmt.Println(finalHandler("hello"))

	// 测试 2：触发 panic
	fmt.Println("\n--- 测试异常流程 ---")
	fmt.Println(finalHandler("bad"))
}