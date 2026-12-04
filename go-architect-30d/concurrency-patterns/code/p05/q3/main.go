package main

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func countShard(ctx context.Context, shard int) (int, error) {
	if shard == 3 || shard == 6 {
		return 0, fmt.Errorf("shard-%d: i/o timeout", shard)
	}
	return 100 * (shard + 1), nil
}

type Report struct {
	Total   int
	Partial bool  // 是否有分库失败
	Err     error // 所有失败原因
}

func Build(ctx context.Context, shards int) Report {
	var g errgroup.Group // 💡 不需要 fail-fast，所以不用 WithContext，零值 Group 就能用
	g.SetLimit(4)

	counts := make([]int, shards)
	errs := make([]error, shards) // 💡 每个分库一个位置，并发写入不同下标，不需要加锁
	for i := range shards {
		g.Go(func() error {
			n, err := countShard(ctx, i)
			counts[i], errs[i] = n, err
			return nil // ⚠ 返回 nil：不触发"第一个错误"的逻辑，其他分库照常执行
		})
	}
	_ = g.Wait()

	total := 0
	for _, c := range counts {
		total += c
	}
	joined := errors.Join(errs...) // 💡 nil 会被自动忽略；全部是 nil 时返回 nil
	return Report{Total: total, Partial: joined != nil, Err: joined}
}

func main() {
	r := Build(context.Background(), 8)
	fmt.Println("total:", r.Total, "partial:", r.Partial)
	fmt.Println(r.Err)
}
