func doWithTimeout(ctx context.Context, d time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, d)
	defer cancel()

	done := make(chan error, 1)   // 必须带缓冲，否则超时后协程泄漏
	go func() { done <- work() }()

	select {
	case err := <-done:// 任务正常结束的标志
		return err
	case <-ctx.Done():// 强制结束的信号
		return ctx.Err()          // context.DeadlineExceeded
	}
}
