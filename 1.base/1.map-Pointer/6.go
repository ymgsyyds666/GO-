package main

import (
	"fmt"
	"os"
	"strings"
)

func readFiles(files []string) (result string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()

	var builder strings.Builder

	for _, filename := range files {
		func() {
			// 注意这里改成了 :=
			file, openErr := os.Open(filename)
			if openErr != nil {
				panic(openErr)
			}
			defer file.Close()

			buf := make([]byte, 1024)
			n, readErr := file.Read(buf)
			if readErr != nil {
				panic(readErr)
			}
			builder.Write(buf[:n])
		}()
	} // 删掉了这里多余的 }

	return builder.String(), nil
}

func main() {
	// 为了方便测试，可以先创建两个测试文件
	os.WriteFile("a.txt", []byte("Hello "), 0644)
	os.WriteFile("b.txt", []byte("World"), 0644)
	defer os.Remove("a.txt")
	defer os.Remove("b.txt")

	files := []string{"a.txt", "b.txt"}
	result, err := readFiles(files)
	if err != nil {
		fmt.Println("出错：", err)
		return
	}
	fmt.Println("读取结果：", result)
}