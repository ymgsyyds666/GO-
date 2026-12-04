package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Group struct {
	wg      sync.WaitGroup
	errOnce sync.Once
	err     error
	cancel  context.CancelFunc
	sem     chan struct{}
}

func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	return &Group{cancel: cancel}, ctx
}

func (g *Group) SetLimit(n int) { g.sem = make(chan struct{}, n) }

func (g *Group) Go(f func() error) {
	if g.sem != nil {
		g.sem <- struct{}{} // 获取许可
	}
	g.wg.Add(1)
	go func() {
		defer func() {
			if g.sem != nil {
				<-g.sem // 释放许可
			}
			g.wg.Done()
		}()
		if err := f(); err != nil {
			g.errOnce.Do(func() {
				g.err = err
				if g.cancel != nil {
					g.cancel()
				}
			})
		}
	}()
}

func (g *Group) Wait() error {
	g.wg.Wait()
	if g.cancel != nil {
		g.cancel()
	}
	return g.err
}

func main() {
	g, ctx := WithContext(context.Background())
	g.SetLimit(2)
	for i := range 6 {
		g.Go(func() error {
			select {
			case <-time.After(time.Duration(10*(i+1)) * time.Millisecond):
				if i == 2 {
					return errors.New("task 2 failed")
				}
				fmt.Println("task", i, "done")
				return nil
			case <-ctx.Done():
				fmt.Println("task", i, "canceled")
				return ctx.Err()
			}
		})
	}
	fmt.Println("Wait:", g.Wait())
}
