# Go 面向对象与接口（D4 复习笔记）

## 一、核心知识点

### 1. struct + 方法：Go 的"类"

- Go 没有 `class`。
- `struct` 负责装数据。
- 方法通过接收者绑定行为。
- 指针接收者可以修改原对象，值接收者操作的是副本。

```go
type User struct {
    Name string
}

func (u *User) Rename(name string) {
    u.Name = name
}
```

### 2. 构造函数：NewXxx 工厂函数

- Go 没有构造函数语法。
- 通常用 `NewXxx` 返回初始化好的结构体。
- 必填参数放函数签名里，可选参数用 `...Option`。

```go
func NewUser(name string) *User {
    return &User{Name: name}
}
```

### 3. 嵌入：组合代替继承

- 结构体嵌入字段和方法。
- 外层同名方法会覆盖内层方法。
- 这是组合，不是 C++ 那种继承。

```go
type Animal struct {
    Name string
}

func (a Animal) Speak() string {
    return "..."
}

type Dog struct {
    Animal
}

func (d Dog) Speak() string {
    return "woof"
}
```

### 4. 接口：隐式实现

- 不需要 `implements`。
- 只要方法集满足接口，就自动实现。
- 接口越小越好，通常由使用方定义。

```go
type Speaker interface {
    Speak() string
}

var _ Speaker = Dog{} // 编译期检查
```

### 5. 类型断言：从接口里取回具体类型

- `v, ok := x.(T)` 是安全写法。
- `x.(T)` 失败会 panic。

```go
var x any = "hello"
s, ok := x.(string) // ok == true
```

### 6. nil 接口陷阱：必考

- 接口底层是 `(type, value)`。
- 只有 type 和 value 都为 nil，接口才等于 nil。

```go
func do() error {
    var e *MyErr = nil
    return e // 接口不是 nil
}
```

正确写法：

```go
func do() error {
    return nil
}
```

### 7. Option 模式：默认值 + 按需覆盖

- `type Option func(*T)`
- `WithXxx` 返回闭包。
- `NewXxx` 先给默认值，再遍历执行选项。

```go
type Option func(*Server)

func WithAddr(a string) Option {
    return func(s *Server) {
        s.addr = a
    }
}
```

---

## 二、小例题

### 例题 1：接口实现判断

```go
type Reader interface {
    Read() string
}

type A struct{}

func (a A) Read() string { return "A" }

type B struct{}

func (b *B) Read() string { return "B" }

var r1 Reader = A{}   // 
var r2 Reader = &B{}  // 
var r3 Reader = B{}   // 
```

答案：

- `r1`：`A` 有 `Read()`。
- `r2`：`*B` 有 `Read()`。
- `r3`：`B` 没有 `Read()`，只有 `*B` 有。

### 例题 2：类型断言

```go
var x any = 42
v, ok := x.(string)
```

答案：

- `v == ""`
- `ok == false`
- 不会 panic，因为用了双返回值形式。

### 例题 3：nil 接口

```go
type Err struct{}

func (e *Err) Error() string { return "err" }

func f() error {
    var e *Err = nil
    return e
}

func main() {
    err := f()
    fmt.Println(err == nil)
}
```

答案：

- 输出 `false`。
- 因为接口里 type 是 `*Err`，value 是 `nil`，接口整体不等于 nil。

### 例题 4：Option 模式

```go
type Server struct {
    addr string
    port int
}

type Option func(*Server)

func WithPort(p int) Option {
    return func(s *Server) {
        s.port = p
    }
}

func NewServer(addr string, opts ...Option) *Server {
    s := &Server{addr: addr, port: 8080}
    for _, o := range opts {
        o(s)
    }
    return s
}

srv := NewServer("0.0.0.0", WithPort(9090))
```

答案：

- `addr = "0.0.0.0"`
- `port = 9090`
- 默认 `8080` 被 `WithPort(9090)` 覆盖。

---

## 三、业务综合题

### 题目

实现一个简易消息发送器：

1. 定义接口 `Sender`，有方法 `Send(msg string) error`。
2. 实现 `ConsoleSender`，把消息打印到控制台。
3. 实现 `FileSender`，把消息写入文件。
4. 使用 Option 模式创建 `FileSender`：
   - 默认文件路径是 `output.log`
   - 可通过 `WithPath(path string)` 覆盖
5. 写一个函数 `Notify(sender Sender, msg string) error`，只依赖 `Sender` 接口。
6. 演示通过接口切换不同发送器。

### 参考答案

```go
package main

import (
    "fmt"
    "os"
)

// 1. 接口
type Sender interface {
    Send(msg string) error
}

// 2. ConsoleSender
type ConsoleSender struct{}

func (c ConsoleSender) Send(msg string) error {
    fmt.Println("[console]", msg)
    return nil
}

// 3. FileSender
type FileSender struct {
    path string
}

func (f *FileSender) Send(msg string) error {
    return os.WriteFile(f.path, []byte(msg+"\n"), 0644)
}

// 4. Option 模式
type FileOption func(*FileSender)

func WithPath(p string) FileOption {
    return func(fs *FileSender) {
        fs.path = p
    }
}

func NewFileSender(opts ...FileOption) *FileSender {
    fs := &FileSender{
        path: "output.log",
    }
    for _, o := range opts {
        o(fs)
    }
    return fs
}

// 5. 依赖接口
func Notify(sender Sender, msg string) error {
    return sender.Send(msg)
}

func main() {
    // 使用控制台发送
    Notify(ConsoleSender{}, "hello console")

    // 使用文件发送，覆盖默认路径
    sender := NewFileSender(WithPath("message.log"))
    Notify(sender, "hello file")
}
```

### 覆盖知识点

- `Sender` 接口：隐式实现。
- `ConsoleSender` / `FileSender`：struct + 方法。
- `Notify` 函数：接受接口，返回具体错误。
- `NewFileSender`：Option 模式，默认值 + 覆盖。
- `WithPath`：闭包捕获配置。
- 切换实现时，`Notify` 不需要修改。
