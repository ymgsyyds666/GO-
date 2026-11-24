package main

import "fmt"

type Speaker interface {
	Speak()
}

type Dog struct{}

func (d *Dog) Speak() {
	fmt.Println("woof")
}

func main() {
	var s Speaker = &Dog{}
	s.Speak()

	// 下面这行会编译错误,指针引用&
	// var s2 Speaker = Dog{}
}