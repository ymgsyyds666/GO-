package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Geo struct {
	Vendor string
	City   string
}

type Vendor func(ctx context.Context, ip string) (Geo, error)

func Lookup(ctx context.Context, ip string, vendors []Vendor) (Geo, error) {
	ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel() // 💡 赢家返回时会触发 cancel，通知其他参赛者

	type res struct {
		g   Geo
		err error
	}
	ch := make(chan res, len(vendors)) // ⚠ 无缓冲会泄漏：裁判返回后没人读了

	for _, v := range vendors {
		go func() {
			g, err := v(ctx, ip) // 💡 一定要传派生出来的 ctx，cancel 才能生效
			ch <- res{g, err}
		}()
	}

	var errs []error
	for range vendors {
		select {
		case r := <-ch:
			if r.err == nil {
				return r.g, nil
			}
			errs = append(errs, r.err)
		case <-ctx.Done():
			return Geo{}, ctx.Err()
		}
	}
	return Geo{}, errors.Join(errs...)
}

func mk(name string, d time.Duration, err error) Vendor {
	return func(ctx context.Context, ip string) (Geo, error) {
		select {
		case <-time.After(d):
			return Geo{Vendor: name, City: "杭州"}, err
		case <-ctx.Done():
			return Geo{}, ctx.Err()
		}
	}
}

func main() {
	g, err := Lookup(context.Background(), "1.2.3.4", []Vendor{
		mk("ipip", 30*time.Millisecond, nil),
		mk("amap", 5*time.Millisecond, errors.New("amap: quota exceeded")),
		mk("tx", 15*time.Millisecond, nil),
	})
	fmt.Println(g.Vendor, err) // tx <nil>

	_, err = Lookup(context.Background(), "1.2.3.4", []Vendor{
		mk("a", 5*time.Millisecond, errors.New("a down")),
		mk("b", 8*time.Millisecond, errors.New("b down")),
	})
	fmt.Println(err)
}
