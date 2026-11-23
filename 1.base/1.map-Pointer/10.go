package main

import "fmt"

// 修改切片元素的值
func ModifyElement(s []int) {
	if len(s) > 0 {
		s[0] = 100
	}
}

// 给切片追加元素（触发扩容）
func AppendElement(s []int) {
	s = append(s, 4)
}

func main() {
	// 2.1 修改元素
	nums1 := []int{1, 2, 3}
	ModifyElement(nums1)
	fmt.Println("2.1 结果:", nums1) // 【思考 3】第一个元素变成 100 了吗？

	// 2.2 追加元素
	nums2 := []int{1, 2, 3} // 假设 len=3, cap=3
	AppendElement(nums2)
	fmt.Println("2.2 结果:", nums2) // 【思考 4】长度变成 4 了吗？
}