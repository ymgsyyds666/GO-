package main

import "fmt"

type Base struct {
	ID int64
}

func (b Base) Hello() string {
	return "base"
}

type Admin struct {
	Base
	Level int
}

func main() {
	a := Admin{
		Base:  Base{ID: 1},
		Level: 9,
	}

	fmt.Println(a.ID, a.Hello())
}