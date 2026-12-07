package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// 辅助函数：返回 JSON 响应
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// 1. 中间件：记录请求耗时
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		// 提示：这里需要调用下一个处理器
		next.ServeHTTP(w, r) // 空1
		log.Printf("[%s] %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	mux := http.NewServeMux()

	// 2. 业务路由：查询订单详情
	// 提示：只允许 GET 方法，路径参数名为 id
	mux.HandleFunc("GET /owers/{id}", func(w http.ResponseWriter, r *http.Request) { // 空2
		// 提示：从请求中提取路径参数 id
		orderID := r.PathValue("id") // 空3

		// 模拟业务逻辑
		writeJSON(w, http.StatusOK, map[string]string{"order_id": orderID, "status": "shipped"})
	})

	// 3. 生产级 Server 配置
	srv := &http.Server{
		Addr:    ":8080",
		Handler: Logging(mux), // 挂载中间件
		// 提示：防止客户端发送请求头过慢 (Slowloris 攻击)
		ReadHeaderTimeout: 5 * time.Second, // 空4
		// 提示：防止写入响应时间过长
		WriteTimeout: 30 * time.Second, // 空5
	}

	// 启动服务（在后台协程运行）
	go func() {
		log.Println("Starting server on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// 4. 优雅关闭逻辑
	// 提示：监听系统中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 空6
	<-quit

	log.Println("Shutting down server...")

	// 提示：创建一个 5 秒的超时上下文，用于等待存量请求结束
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil { // 空7
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	//这块其实是一条“信号 → 通道 → 阻塞等待 → 优雅关闭”的流水线

	log.Println("Server exiting")
}
