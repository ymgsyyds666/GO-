package main

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

type rule struct {
	index    int
	name     string
	required bool
	max      int // -1 表示不限制
}

var cache sync.Map // reflect.Type → []rule

func rulesOf(t reflect.Type) []rule {
	if r, ok := cache.Load(t); ok {
		return r.([]rule) // 💡 快速路径：同一种类型第二次就不再解析了
	}
	var rs []rule
	for i := range t.NumField() {
		f := t.Field(i)
		tag := f.Tag.Get("validate")
		if tag == "" {
			continue
		}
		r := rule{index: i, name: f.Name, max: -1}
		for _, part := range strings.Split(tag, ",") {
			switch {
			case part == "required":
				r.required = true
			case strings.HasPrefix(part, "max="):
				r.max, _ = strconv.Atoi(strings.TrimPrefix(part, "max="))
			}
		}
		rs = append(rs, r)
	}
	actual, _ := cache.LoadOrStore(t, rs) // 💡 并发首次解析时，以先存进去的那份为准
	return actual.([]rule)
}

func Validate(v any) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem() // 💡 允许传入 *T
	}
	if rv.Kind() != reflect.Struct {
		return errors.New("validate: want struct")
	}
	var errs []error
	for _, r := range rulesOf(rv.Type()) {
		fv := rv.Field(r.index)
		if r.required && fv.IsZero() {
			errs = append(errs, fmt.Errorf("%s is required", r.name))
			continue
		}
		if r.max < 0 {
			continue
		}
		switch fv.Kind() {
		case reflect.String:
			if n := len([]rune(fv.String())); n > r.max { // 💡 按字符数而不是字节数（中文）
				errs = append(errs, fmt.Errorf("%s length %d > %d", r.name, n, r.max))
			}
		case reflect.Int, reflect.Int64:
			if fv.Int() > int64(r.max) {
				errs = append(errs, fmt.Errorf("%s %d > %d", r.name, fv.Int(), r.max))
			}
		}
	}
	return errors.Join(errs...)
}

type CreateOrderReq struct {
	UserID  int64  `validate:"required"`
	Remark  string `validate:"max=10"`
	Count   int    `validate:"required,max=99"`
	Channel string
}

func main() {
	fmt.Println("ok:", Validate(CreateOrderReq{UserID: 1, Count: 2, Remark: "尽快发货"}))
	fmt.Println(Validate(&CreateOrderReq{Count: 120, Remark: "这是一条非常非常长的备注信息"}))

	var wg sync.WaitGroup // 并发调用：sync.Map 保证缓存是安全的
	for range 100 {
		wg.Add(1)
		go func() { defer wg.Done(); _ = Validate(CreateOrderReq{UserID: 1, Count: 1}) }()
	}
	wg.Wait()
	n := 0
	cache.Range(func(k, v any) bool { n++; return true })
	fmt.Println("缓存的类型数:", n)
}
