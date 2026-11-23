package main

import (
	"fmt"
)

func f() {
	for i := 0; i < 3; i++ {
		defer fmt.Println(i) // 参数在 defer 时求值 → 输出 2 1 0（LIFO）
	}
}

func main() {
	// 结构完全正确：初始化语句 + 变量作用域限制
	f()
	
}