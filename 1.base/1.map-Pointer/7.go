package main

import (
	"fmt"
)

func counter() func() int {
	n := 0
	return func() int { n++; return n }
}

func main() {
	// 为了方便测试，可以先创建两个测试文件
	c := counter()
fmt.Println(c(), c(), c())  // 1 2 3
}