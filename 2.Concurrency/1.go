// 实战题目：高并发“商品聚合详情”接口开发
// 业务场景：
// 用户访问商品详情页，你的服务需要作为 BFF（Backend For Frontend）层，聚合三个下游微服务的数据：
// 基础信息服务（MySQL）：获取商品名称、价格（通常很快，约 50ms）
// 库存服务（Redis）：获取实时库存（网络抖动时可能变慢）
// 评价服务（RPC）：获取用户评价列表（历史遗留服务，偶尔会卡顿）
// 架构与工程要求：
// 全链路追踪：在 HTTP 中间件生成 traceID，通过 Context 透传至所有下游，并在所有日志中打印。
// 全局超时兜底：网关给该接口的 SLA 是 1 秒，你的接口整体处理时间不能超过 800ms（预留 200ms 给网关处理响应）。
// 并发编排与局部超时：并行调用上述三个下游服务。其中，评价服务不稳定，需单独为其设置 300ms 的局部超时。
// 优雅降级：如果评价服务超时或失败，不能影响主流程，需返回默认的空评价列表；但基础信息或库存失败，则直接返回错误。
// 资源安全：绝对不能出现 Goroutine 泄漏或定时器泄漏。
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"
)

// ==========================================
// 考点一：Context Key 的安全定义与元数据管理
// ==========================================

// TODO 1: 定义一个自定义类型 ctxKey，防止与其他包的 Key 发生冲突
// 提示：使用 type ctxKey string
type  ctxKey string 

const traceIDKey ctxKey = "traceID"

// InjectTraceID 贴标签（在中间件中调用）
func InjectTraceID(ctx context.Context, traceID string) context.Context {
	// TODO 2: 使用 context.WithValue 将 traceID 注入到 ctx 中
	return context.WithValue(ctx,traceID,traceIDKey)
}

// TraceIDFrom 撕标签（在业务层调用，封装类型断言防 panic）
//这个代码不够优化，后续需要优化，目前先跑通
func TraceIDFrom(ctx context.Context) string {
	// TODO 3: 从 ctx 中安全地取出 traceID，并进行类型断言
	// 提示：使用 v, ok := ctx.Value(traceIDKey).(string)
	if id, ok := ctx.Value(traceIDKey).(string); ok {
		return id
	}
	return "unknown" // 兜底，防止 panic
}

// ==========================================
// 考点二：模拟下游 IO 调用（监听取消信号）
// ==========================================

// fetchBaseInfo 模拟极快的基础信息获取
//这个代码也需要优化，后续修改取消优先
func fetchBaseInfo(ctx context.Context, productID string) (string, error) {
	traceID := TraceIDFrom(ctx)
	log.Printf("[%s] 开始获取基础信息...", traceID)

	// TODO 4: 使用 select 监听 ctx.Done() 和 time.After
	// 要求：如果 50ms 后返回正常结果；如果 ctx 被取消，返回 ctx.Err()
	select {
	case <-time.After(50 * time.Millisecond):
		return fmt.Sprintf("商品-%s-高端智能设备", productID), nil
	// 请补充 case 监听 ctx.Done()
	case <- ctx.Done():
		return "", ctx.Err()
	}
}

// fetchReviews 模拟不稳定的评价服务
func fetchReviews(ctx context.Context, productID string) ([]string, error) {
	traceID := TraceIDFrom(ctx)
	log.Printf("[%s] 开始获取评价...", traceID)

	// 模拟 50% 概率 200ms 返回，50% 概率卡死 2 秒
	delay := 200 * time.Millisecond
	if rand.Float64() > 0.5 {
		delay = 2 * time.Second
	}

	select {
	case <-time.After(delay):
		return []string{"质量很好", "物流很快"}, nil
	case <-ctx.Done():
		log.Printf("[%s] 获取评价被中断: %v", traceID, ctx.Err())
		return nil, ctx.Err()
	}
}

// ==========================================
// 考点三：并发编排、局部超时与优雅降级
// ==========================================

type ProductDetail struct {
	Name    string   `json:"name"`
	Reviews []string `json:"reviews"`
}

func GetProductDetail(ctx context.Context, productID string) (*ProductDetail, error) {
	traceID := TraceIDFrom(ctx)

	// TODO 5: 使用 errgroup.WithContext 创建并发组
	// 提示：当任意一个 goroutine 返回 error 时，errgroup 会自动取消 ctx
	g, ctx := errgroup.WithContext(ctx)

	var (
		name    string
		reviews []string
	)

	// 并发任务 1：获取基础信息
	g.Go(func() error {
		var err error
		name, err = fetchBaseInfo(ctx, productID)
		return err
	})

	// 并发任务 2：获取评价（带局部超时与优雅降级）
	g.Go(func() error {
		// TODO 6: 为评价服务派生一个 300ms 的局部超时 Context
		// 提示：使用 context.WithTimeout，并且必须 defer cancel()
		reviewCtx, cancel := context.WithTimeout(ctx,300*time.Millisecond)
		//time.Millisecond是1MS
		defer cancel()

		var err error
		reviews, err = fetchReviews(reviewCtx, productID)

		// TODO 7: 实现优雅降级逻辑
		// 要求：如果 err 是 context.DeadlineExceeded 或 context.Canceled，
		// 则给 reviews 赋一个空切片 []string{}，并 return nil（吞掉错误，不影响主流程）
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
				log.Printf("[%s] 评价服务降级，返回空列表", traceID)
				reviews = []string{}
				return nil
			}
			return err // 其他未知错误，正常返回
		}
		return nil
	})

	// TODO 8: 等待所有 goroutine 结束，并处理错误
	if err :=g.wait(); err != nil {
		log.Printf("[%s] 聚合详情失败: %v", traceID, err)
		return nil, err
	}

	return &ProductDetail{
		Name:    name,
		Reviews: reviews,
	}, nil
}

// ==========================================
// 考点四：HTTP 中间件（注入元数据与全局超时）
// ==========================================

// TraceMiddleware 全局中间件：注入 TraceID 和 全局超时
func TraceMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. 生成或提取 TraceID
		traceID := r.Header.Get("X-Trace-ID")
		if traceID == "" {
			traceID = fmt.Sprintf("trace-%d", time.Now().UnixNano())
		}

		// TODO 9: 调用 InjectTraceID 将 traceID 注入到 r.Context() 中

		ctx := InjectTraceID(r.Context(),traceID)

		// TODO 10: 设置全局超时兜底（800ms），并 defer cancel()
		ctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
		defer cancel()

		// TODO 11: 将新的 ctx 重新挂载到 Request 上，并调用下一个 Handler
		// 提示：使用 r.WithContext(ctx)
		next(w,  r.WithContext(ctx))
	}
}

func handleGetProduct(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	traceID := TraceIDFrom(ctx)

	// 调用 Service 层
	detail, err := GetProductDetail(ctx, "P1001")
	if err != nil {
		log.Printf("[%s] 响应错误: %v", traceID, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	log.Printf("[%s] 响应成功: %+v", traceID, detail)
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Success: %+v", detail)
}

func main() {
	http.HandleFunc("/product", TraceMiddleware(handleGetProduct))
	log.Println("Server starting on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}