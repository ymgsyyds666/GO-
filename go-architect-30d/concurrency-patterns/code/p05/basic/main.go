package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

type User struct {
	ID   int
	Name string
}

func getUser(ctx context.Context, id int) (User, error) {
	select {
	case <-time.After(10 * time.Millisecond):
		return User{ID: id, Name: fmt.Sprintf("user-%d", id)}, nil
	case <-ctx.Done():
		return User{}, ctx.Err()
	}
}

func GetUsers(ctx context.Context, ids []int) ([]User, error) {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(8) // 💡 在第一次 Go 之前调用
	users := make([]User, len(ids))
	for i, id := range ids {
		g.Go(func() error {
			u, err := getUser(ctx, id)
			if err != nil {
				return fmt.Errorf("get user %d: %w", id, err)
			}
			users[i] = u // 每个任务写自己的下标，不需要加锁
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return users, nil
}

func main() {
	ids := make([]int, 40)
	for i := range ids {
		ids[i] = i + 1
	}
	start := time.Now()
	us, err := GetUsers(context.Background(), ids)
	// 40 个 / 8 并发 × 10ms ≈ 50ms
	fmt.Println(len(us), us[39].Name, err, time.Since(start) < 150*time.Millisecond)
}
