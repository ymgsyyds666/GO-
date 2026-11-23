package main

import "fmt"

type User struct {
	Name string
	Age  int
}

// 场景 A：传值
func UpdateValue(u User) {
	u.Age = 30
	u.Name = "Value_Updated"
}

// 场景 B：传指针
func UpdatePointer(u *User) {
	u.Age = 30
	u.Name = "Pointer_Updated"
}

func main() {
	user := User{Name: "Tom", Age: 20}
	
	UpdateValue(user)
	fmt.Printf("场景A结果: %+v\n", user) // 【思考 1】这里会打印什么？
	
	UpdatePointer(&user)
	fmt.Printf("场景B结果: %+v\n", user) // 【思考 2】这里会打印什么？
}