package main

import "fmt"

type Product struct {
	ID   int
	Name string
}

func main() {
	products := []Product{
		{1, "iPhone"},
		{2, "MacBook"},
		{3, "iPad"},
	}

	var pointers []*Product

	// 【思考 5】这个循环执行完，pointers 里面存的三个指针，分别指向什么？
	for _, p := range products {
		pointers = append(pointers, &p) 
	}

	for _, ptr := range pointers {
		fmt.Printf("ID: %d, Name: %s\n", ptr.ID, ptr.Name)
	}
}