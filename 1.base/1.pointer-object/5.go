package main

import (
	"fmt"
	"time"
)

type PaymentService struct {
	merchantID   string
	apiKey       string
	timeout      time.Duration
	sandbox      bool
	callbackURL  string
	maxRetries   int
}

type Option func(*PaymentService)

func WithTimeout(d time.Duration) Option {
	return func(s *PaymentService) {
		s.timeout = d
	}
}

func WithSandbox(enabled bool) Option {
	return func(s *PaymentService) {
		s.sandbox = enabled
	}
}

func WithCallbackURL(url string) Option {
	return func(s *PaymentService) {
		s.callbackURL = url
	}
}

func WithMaxRetries(n int) Option {
	return func(s *PaymentService) {
		if n > 0 {
			s.maxRetries = n
		}
	}
}

func NewPaymentService(merchantID, apiKey string, opts ...Option) *PaymentService {
	s := &PaymentService{
		merchantID: merchantID,
		apiKey:     apiKey,
		timeout:    10 * time.Second,
		sandbox:    false,
		maxRetries: 3,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *PaymentService) Pay(orderID string, amount float64) error {
	mode := "production"
	if s.sandbox {
		mode = "sandbox"
	}
	fmt.Printf("[%s] 商户=%s, 订单=%s, 金额=%.2f, 超时=%v, 重试=%d, 回调=%s\n",
		mode, s.merchantID, orderID, amount, s.timeout, s.maxRetries, s.callbackURL)
	return nil
}

func main() {
	// 场景1：开发环境，用沙箱 + 长超时
	dev := NewPaymentService("M001", "key-dev",
		WithSandbox(true),
		WithTimeout(30*time.Second),
	)
	dev.Pay("ORD-001", 99.9)

	// 场景2：生产环境，只配回调地址，其他全用默认
	prod := NewPaymentService("M001", "key-prod",
		WithCallbackURL("https://myapp.com/callback"),
	)
	prod.Pay("ORD-002", 199.0)

	// 场景3：什么都不配，全默认
	defaultSvc := NewPaymentService("M001", "key-default")
	defaultSvc.Pay("ORD-003", 50.0)
}