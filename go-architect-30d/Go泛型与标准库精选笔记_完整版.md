# Go 泛型与标准库精选笔记（完整版）

> 整理时间：2026-11-24  
> 说明：每节均包含「知识点 / 例题 / 例题答案 / 业务题 / 业务题参考答案」，可直接用于复习与编码练习。

---

## 目录

- 13. 泛型 Generics
- 14. 标准库精选
  - 14.1 strconv / time / os
  - 14.2 io / bufio
  - 14.3 encoding/json
  - 14.4 log/slog
  - 14.5 embed
  - 14.6 其他高频库（context / sync / errgroup / net-http / os-exec / flag-os / 杂项）

---

## 13. 泛型 Generics

### 知识点

- Go 1.18 引入泛型。
- 泛型适合：**容器、工具函数、算法库**。
- 业务代码不要为了泛型而泛型。
- Go 社区共识：**接口用于行为抽象，泛型用于类型抽象。**

### 常用约束

| 约束 | 含义 | 适用场景 |
|---|---|---|
| `any` | 任意类型，等价 `interface{}` | 存储、传递、容器 |
| `comparable` | 支持 `==` 和 `!=` | 查找、去重、map key |
| `cmp.Ordered` | 支持 `<`、`>` 比较（数值/字符串） | 排序、求最大/最小值 |

`~int` 表示：**底层类型是 `int` 的类型也可以匹配**。例如：

```go
type MyInt int
```

`MyInt` 的底层类型是 `int`，所以可以匹配 `~int`。用 `|` 可以把多个类型连起来构成约束：

```go
type Number interface {
    ~int | ~int64 | ~float64
}
```

### 基础示例

```go
// 泛型函数：Map
func Map[T, U any](in []T, f func(T) U) []U {
    out := make([]U, 0, len(in))
    for _, v := range in {
        out = append(out, f(v))
    }
    return out
}

// 约束 + 泛型函数：Sum
type Number interface {
    ~int | ~int64 | ~float64
}

func Sum[T Number](nums []T) T {
    var total T
    for _, n := range nums {
        total += n
    }
    return total
}

// 泛型类型：Stack
type Stack[T any] struct {
    items []T
}

func (s *Stack[T]) Push(v T) {
    s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
    var zero T
    if len(s.items) == 0 {
        return zero, false
    }
    v := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return v, true
}
```

### 例题

1. 写出一个泛型函数 `Contains[T comparable](slice []T, item T) bool`。
2. 为什么 `Contains` 必须用 `comparable`，不能用 `any`？
3. 写出一个泛型 `Max[T cmp.Ordered](a, b T) T`。
4. `Stack[T]` 的 `Pop` 为什么要返回 `(T, bool)`？

### 例题答案

```go
func Contains[T comparable](slice []T, item T) bool {
    for _, v := range slice {
        if v == item {
            return true
        }
    }
    return false
}
```

**为什么必须用 `comparable`？**

因为函数内部使用了 `v == item`。`any` 只表示“任意类型”，但 Go 编译器不能保证任意类型都支持 `==`。例如 `[]int`、`map[string]int`、`func()` 都不可比较。`comparable` 表示：**编译器能保证这个类型支持 `==` 和 `!=`**。

```go
import "cmp"

func Max[T cmp.Ordered](a, b T) T {
    if a > b {
        return a
    }
    return b
}
```

这里必须用 `cmp.Ordered`，因为函数里用了 `>`。只有 `cmp.Ordered` 约束才能保证类型支持大小比较。

`Pop` 返回 `(T, bool)` 的原因是：

- 如果栈为空，`T` 只能返回零值 `var zero T`。
- 但零值本身可能是合法数据，比如 `int` 的 `0`、`string` 的 `""`。
- 所以需要第二个返回值 `bool`，告诉调用者“是否真的取到了元素”。

### 业务题

实现一个通用缓存：

```go
type Cache[K comparable, V any] struct {
    data map[K]V
}
```

要求：

- `Set(k K, v V)`
- `Get(k K) (V, bool)`
- `Delete(k K)`
- 写一个单元测试，分别用 `Cache[string]int` 和 `Cache[int]string` 验证。

### 业务题参考答案

```go
package cache

type Cache[K comparable, V any] struct {
    data map[K]V
}

func NewCache[K comparable, V any]() *Cache[K, V] {
    return &Cache[K, V]{
        data: make(map[K]V),
    }
}

func (c *Cache[K, V]) Set(k K, v V) {
    c.data[k] = v
}

func (c *Cache[K, V]) Get(k K) (V, bool) {
    v, ok := c.data[k]
    return v, ok
}

func (c *Cache[K, V]) Delete(k K) {
    delete(c.data, k)
}
```

测试示例：

```go
package cache

import "testing"

func TestCacheStringInt(t *testing.T) {
    c := NewCache[string, int]()

    c.Set("a", 1)
    c.Set("b", 2)

    v, ok := c.Get("a")
    if !ok || v != 1 {
        t.Fatalf("expected 1, got %d, ok=%v", v, ok)
    }

    _, ok = c.Get("c")
    if ok {
        t.Fatal("expected not found")
    }

    c.Delete("a")
    _, ok = c.Get("a")
    if ok {
        t.Fatal("expected deleted")
    }
}

func TestCacheIntString(t *testing.T) {
    c := NewCache[int, string]()

    c.Set(1, "hello")
    c.Set(2, "world")

    v, ok := c.Get(1)
    if !ok || v != "hello" {
        t.Fatalf("expected hello, got %s, ok=%v", v, ok)
    }
}
```

---

## 14. 标准库精选

### 14.1 strconv / time / os

#### 知识点

- `strconv.Atoi`：字符串转整数。
- `strconv.Itoa`：整数转字符串。
- `strconv.ParseFloat` / `strconv.FormatBool`：解析 / 格式化。
- `time.Now()` 获取当前时间。
- `time.Format` 使用固定参考时间：`2006-01-02 15:04:05`。
- `time.Since(start)` 返回 `time.Duration`。
- `os.Getenv`、`os.ReadFile`、`os.WriteFile`、`os.MkdirAll` 常用于文件和环境变量。

Go 的时间格式化不用 `yyyy-MM-dd`，而是用固定参考时间 **2006-01-02 15:04:05**。  
记忆方式：**1 月 2 日 3 点 4 分 5 秒，06 年，-0700 时区**。

#### 例题

```go
n, err := strconv.Atoi("42")
s := strconv.Itoa(42)
f, err := strconv.ParseFloat("3.14", 64)
b := strconv.FormatBool(true)

now := time.Now()
fmt.Println(now.Format("2006-01-02 15:04:05"))

t, err := time.Parse("2006-01-02", "2026-11-18")

d := 1500 * time.Millisecond
fmt.Println(d.Seconds()) // 1.5
```

问：

1. `time.Parse` 的模板为什么必须写 `2006-01-02`？
2. `time.Since(start)` 返回什么类型？
3. `os.WriteFile` 的第三个参数 `0644` 表示什么？

#### 例题答案

1. Go 的时间格式化不使用 `yyyy-MM-dd`，而是用一个固定参考时间：**2006-01-02 15:04:05**。记忆方式：**1 月 2 日 3 点 4 分 5 秒，06 年，-0700 时区**。模板里的每个数字都有含义。

2. `time.Since(start)` 返回 `time.Duration` 类型。

3. `0644` 是文件权限（八进制）：所有者读写、同组用户只读、其他用户只读。

#### 业务题

实现一个日志文件名生成函数：

```go
func LogFileName(prefix string, t time.Time) string
```

要求：

- 输出格式：`prefix-20060102-150405.log`
- 如果目录不存在，自动创建。
- 写入一行日志内容。

#### 业务题参考答案

```go
package logger

import (
    "os"
    "path/filepath"
    "time"
)

func LogFileName(prefix string, t time.Time) string {
    return prefix + "-" + t.Format("20060102-150405") + ".log"
}

func WriteLog(dir, prefix, content string) error {
    t := time.Now()
    name := LogFileName(prefix, t)
    path := filepath.Join(dir, name)

    if err := os.MkdirAll(dir, 0755); err != nil {
        return err
    }

    return os.WriteFile(path, []byte(content+"\n"), 0644)
}
```

---

### 14.2 io / bufio

#### 知识点

- `io.Reader` / `io.Writer` 是 Go I/O 的核心抽象，可自由组合。
- `io.Copy(dst, src)`：把任意 reader 拷贝到 writer（先目标、后源）。
- `io.TeeReader(r, w)`：边读边写（打日志、算校验）。
- `io.MultiWriter(w1, w2)`：同时写多处。
- 大文件不要直接用 `os.ReadFile` 全部读进内存。
- `bufio.Scanner` 适合按行读取，可用 `sc.Buffer` 调大单行上限。

#### 例题

```go
f, err := os.Open("big.log")
if err != nil {
    log.Fatal(err)
}
defer f.Close()

sc := bufio.NewScanner(f)
sc.Buffer(make([]byte, 64*1024), 1024*1024) // 调大单行上限
for sc.Scan() {
    line := sc.Text()
}
if err := sc.Err(); err != nil {
    log.Fatal(err)
}
```

问：

1. 为什么大文件推荐用 `bufio.Scanner`？
2. `io.Copy(dst, src)` 的参数顺序是什么？
3. `io.TeeReader` 适合什么场景？

#### 例题答案

1. 因为 `bufio.Scanner` 会按行缓冲读取，不会一次性把整个文件加载到内存，适合处理大日志文件。

2. `io.Copy(dst, src)` 的参数顺序是：**先目标 writer，再源 reader**。语义是：把 `src` 的内容拷贝到 `dst`。

3. `io.TeeReader(r, w)` 适合“边读边写”的场景，例如：读取请求体时顺便写日志；读取数据时顺便算校验和；调试时把原始数据复制到另一个 writer。

#### 业务题

实现一个函数：

```go
func CountErrorLines(r io.Reader) (int, error)
```

要求：

- 按行读取。
- 统计包含 `"ERROR"` 的行数。
- 写一个测试，用 `strings.NewReader` 构造输入。

#### 业务题参考答案

```go
package logutil

import (
    "bufio"
    "io"
    "strings"
)

func CountErrorLines(r io.Reader) (int, error) {
    sc := bufio.NewScanner(r)
    count := 0
    for sc.Scan() {
        if strings.Contains(sc.Text(), "ERROR") {
            count++
        }
    }
    return count, sc.Err()
}
```

测试示例：

```go
package logutil

import (
    "strings"
    "testing"
)

func TestCountErrorLines(t *testing.T) {
    input := "INFO ok\nERROR timeout\nWARN slow\nERROR crash\n"
    n, err := CountErrorLines(strings.NewReader(input))
    if err != nil {
        t.Fatal(err)
    }
    if n != 2 {
        t.Fatalf("expected 2, got %d", n)
    }
}
```

---

### 14.3 encoding/json

#### 知识点

- `json.Marshal`：结构体转 JSON。
- `json.Unmarshal`：JSON 转结构体。
- 字段必须导出（首字母大写）才能序列化。
- `omitempty` 会在零值时省略字段。
- `omitempty` 对 `0`、`false`、`""`、`nil` 都生效，分不清“没传”和“传了零值” → 用 `*int` 等指针类型或自定义类型。
- 数字精度问题可用 `json.Number` 或 `dec.UseNumber()`。
- 大 JSON 数组可用 `json.NewDecoder` + `dec.More()` 流式解码，避免 OOM。

#### 例题

```go
type Order struct {
    ID      int64     `json:"id"`
    Amount  float64   `json:"amount"`
    Remark  string    `json:"remark,omitempty"`
    Created time.Time `json:"created_at"`
}

data, _ := json.Marshal(o)
json.Unmarshal(data, &o)

// 流式解码大 JSON 数组
dec := json.NewDecoder(r)
for dec.More() {
    var item Item
    if err := dec.Decode(&item); err != nil {
        break
    }
}
```

问：

1. `Remark` 为空字符串时，JSON 里还会出现吗？
2. 如果 `Amount` 是 `0`，加了 `omitempty` 会怎样？
3. 为什么 `id` 字段必须写成 `ID`？

#### 例题答案

1. 不会。`Remark` 是 `string`，零值是 `""`。加了 `omitempty` 后，空字符串会被省略。

2. 如果 `Amount` 加了 `omitempty`，值为 `0` 时也会被省略。但 `0` 可能是合法金额，所以金额字段通常不建议加 `omitempty`。

3. 因为 `json.Marshal` / `json.Unmarshal` 只能处理**导出字段**。Go 里只有首字母大写的字段才是导出字段。

#### 业务题

实现订单序列化：

```go
func MarshalOrder(o Order) ([]byte, error)
func UnmarshalOrder(data []byte) (Order, error)
```

要求：

- 写测试验证 `omitempty` 行为。
- 写测试验证 `time.Time` 序列化格式。
- 选做：用 `json.NewDecoder` 解析一个大 JSON 数组。

#### 业务题参考答案

```go
package order

import (
    "encoding/json"
    "time"
)

type Order struct {
    ID      int64     `json:"id"`
    Amount  float64   `json:"amount"`
    Remark  string    `json:"remark,omitempty"`
    Created time.Time `json:"created_at"`
}

func MarshalOrder(o Order) ([]byte, error) {
    return json.Marshal(o)
}

func UnmarshalOrder(data []byte) (Order, error) {
    var o Order
    err := json.Unmarshal(data, &o)
    return o, err
}
```

测试示例：

```go
package order

import (
    "strings"
    "testing"
    "time"
)

func TestMarshalOrderOmitEmpty(t *testing.T) {
    o := Order{
        ID:      1,
        Amount:  99.9,
        Remark:  "",
        Created: time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC),
    }

    data, err := MarshalOrder(o)
    if err != nil {
        t.Fatal(err)
    }

    s := string(data)
    if strings.Contains(s, `"remark"`) {
        t.Fatalf("remark should be omitted, got: %s", s)
    }
}

func TestMarshalOrderTime(t *testing.T) {
    o := Order{
        ID:      2,
        Amount:  10,
        Created: time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC),
    }

    data, err := MarshalOrder(o)
    if err != nil {
        t.Fatal(err)
    }

    s := string(data)
    if !strings.Contains(s, "2026-11-24") {
        t.Fatalf("expected date in JSON, got: %s", s)
    }
}
```

---

### 14.4 log/slog（Go 1.21+，新项目首选）

#### 知识点

- Go 1.21+ 推荐新项目使用 `log/slog`。
- `slog` 支持结构化日志，可输出 JSON 格式，方便日志系统采集。
- `slog.String` / `slog.Int` / `slog.Duration` 用于添加结构化字段。
- `HandlerOptions.Level` 控制日志级别，默认 `LevelInfo`。

#### 例题

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelInfo,
}))

logger.Info("user login",
    slog.String("user_id", "u1"),
    slog.Int("attempt", 3),
    slog.Duration("cost", time.Since(start)),
)
// {"time":"...","level":"INFO","msg":"user login","user_id":"u1","attempt":3,"cost":"1.2ms"}
```

问：

1. `slog.String` / `slog.Int` 的作用是什么？
2. 为什么 JSON 日志更适合线上服务？
3. `Level: slog.LevelInfo` 会过滤哪些日志？

#### 例题答案

1. 它们用于给日志添加**结构化字段**。相比普通字符串拼接，这种方式更稳定、更容易被日志系统解析。

2. JSON 日志每一行都是一个结构化对象，包含 `time`、`level`、`msg` 和自定义字段。日志平台可以直接索引、查询、告警，比纯文本日志更适合线上服务。

3. `LevelInfo` 会输出 `INFO`、`WARN`、`ERROR` 等级日志，但会过滤 `DEBUG` 和更低级别的日志。

#### 业务题

实现一个请求日志函数：

```go
func LogRequest(logger *slog.Logger, method, path string, cost time.Duration)
```

要求：

- 输出 JSON 日志。
- 包含 `method`、`path`、`cost_ms`。
- 写测试验证日志字段存在。

#### 业务题参考答案

```go
package httplog

import (
    "log/slog"
    "time"
)

func LogRequest(logger *slog.Logger, method, path string, cost time.Duration) {
    logger.Info("request",
        slog.String("method", method),
        slog.String("path", path),
        slog.Int64("cost_ms", cost.Milliseconds()),
    )
}
```

测试示例：

```go
package httplog

import (
    "bytes"
    "log/slog"
    "strings"
    "testing"
    "time"
)

func TestLogRequest(t *testing.T) {
    var buf bytes.Buffer
    logger := slog.New(slog.NewJSONHandler(&buf, nil))

    LogRequest(logger, "GET", "/users", 123*time.Millisecond)

    out := buf.String()
    if !strings.Contains(out, `"method":"GET"`) {
        t.Fatalf("missing method, got: %s", out)
    }
    if !strings.Contains(out, `"path":"/users"`) {
        t.Fatalf("missing path, got: %s", out)
    }
    if !strings.Contains(out, `"cost_ms":123`) {
        t.Fatalf("missing cost_ms, got: %s", out)
    }
}
```

---

### 14.5 embed：把静态文件打进二进制

#### 知识点

- `embed` 可以把静态文件打包进二进制。
- 适合嵌入 HTML、配置、证书、模板文件。
- `//go:embed` 必须紧贴变量声明，中间不能有空行，否则编译器不把它当指令。
- 嵌入目录时，默认不包含以 `.` 或 `_` 开头的文件；需要时使用 `all:` 前缀。
- `embed.FS` 是一个虚拟文件系统，可配合 `http.FS` 提供静态文件服务。

#### 例题

```go
import "embed"

//go:embed web/*
var webFS embed.FS

http.Handle("/", http.FileServer(http.FS(webFS)))
```

问：

1. `//go:embed` 注释为什么不能有空行？
2. `embed.FS` 和 `http.FS` 分别做什么？
3. 使用 `embed` 后部署有什么好处？

#### 例题答案

1. `//go:embed` 是 Go 的编译指令，必须紧挨着下面的变量声明。如果中间有空行，编译器就不会把它当作 embed 指令。

2. `embed.FS` 表示编译时嵌入的文件系统。`http.FS` 把它转换成 `http.FileSystem`，这样就能交给 `http.FileServer` 使用。

3. 好处包括：只需分发一个二进制文件；不会丢失静态资源文件；不需要额外配置 Nginx 或静态目录路径；前端资源被编译进二进制后也不容易被意外篡改。

#### 业务题

实现一个静态文件服务：

- 把 `static/` 目录嵌入程序。
- 启动 HTTP 服务，访问 `/` 返回 `static/index.html`。
- 写一个测试，验证 `webFS.ReadFile("static/index.html")` 能读到内容。

#### 业务题参考答案

```go
package web

import (
    "embed"
    "net/http"
)

//go:embed static/*
var webFS embed.FS

func Handler() http.Handler {
    // 把嵌入的 static 目录交给 http.FileServer
    fs := http.FS(webFS)
    return http.StripPrefix("/", http.FileServer(fs))
}

func FS() embed.FS {
    return webFS
}
```

测试示例：

```go
package web

import "testing"

func TestEmbedRead(t *testing.T) {
    data, err := FS().ReadFile("static/index.html")
    if err != nil {
        t.Fatalf("read embed file failed: %v", err)
    }
    if len(data) == 0 {
        t.Fatal("expected non-empty content")
    }
}
```

> 提示：需保证包目录下存在 `static/index.html`，否则测试会因找不到文件而失败。

---

## 14.6 其他高频库

### 14.6.1 context：超时、取消、请求链路

#### 知识点

- `context.Context` 用于在 goroutine 之间传递取消信号、超时时间和请求级数据。
- 根 context 常用 `context.Background()`，临时占位可用 `context.TODO()`。
- `WithCancel`：手动取消。`WithTimeout`：相对超时。`WithDeadline`：绝对截止时间。`WithValue`：传递请求级数据（trace ID、用户 ID 等）。
- 拿到 `cancel` 后通常要 `defer cancel()`，避免定时器或资源泄漏。
- Context 不应存在结构体里，应作为函数第一个参数显式传递。
- `context.Value` 只适合放链路元信息，不要放业务参数或大对象。

#### 例题

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

select {
case <-time.After(3 * time.Second):
    fmt.Println("done")
case <-ctx.Done():
    fmt.Println(ctx.Err())
}
```

问：

1. 这段代码会输出什么？
2. 为什么必须 `defer cancel()`？
3. `ctx.Err()` 可能返回哪些错误？

#### 例题答案

1. 输出 `context deadline exceeded`。因为超时 2 秒先触发，`time.After(3s)` 还没到。

2. `WithTimeout` 内部会创建定时器。如果不调用 `cancel()`，定时器会等到超时才释放，可能造成资源泄漏。

3. 常见返回：`context.Canceled`（被手动取消）、`context.DeadlineExceeded`（超时或超过截止时间）。

#### 业务题

实现一个带超时的 HTTP 请求函数：

```go
func GetWithTimeout(url string, timeout time.Duration) ([]byte, error)
```

要求：

- 使用 `context.WithTimeout`。
- 使用 `http.NewRequestWithContext`。
- 超时后返回错误，而不是让 goroutine 继续等待。

#### 业务题参考答案

```go
package httpclient

import (
    "context"
    "io"
    "net/http"
    "time"
)

func GetWithTimeout(url string, timeout time.Duration) ([]byte, error) {
    ctx, cancel := context.WithTimeout(context.Background(), timeout)
    defer cancel()

    req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
    if err != nil {
        return nil, err
    }

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    return io.ReadAll(resp.Body)
}
```

测试示例：

```go
package httpclient

import (
    "net/http"
    "net/http/httptest"
    "testing"
    "time"
)

func TestGetWithTimeoutSuccess(t *testing.T) {
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("ok"))
    }))
    defer ts.Close()

    data, err := GetWithTimeout(ts.URL, 2*time.Second)
    if err != nil {
        t.Fatal(err)
    }
    if string(data) != "ok" {
        t.Fatalf("expected ok, got %s", data)
    }
}

func TestGetWithTimeoutFail(t *testing.T) {
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        time.Sleep(3 * time.Second)
    }))
    defer ts.Close()

    _, err := GetWithTimeout(ts.URL, 500*time.Millisecond)
    if err == nil {
        t.Fatal("expected timeout error")
    }
}
```

---

### 14.6.2 sync：Mutex、RWMutex、sync.Map

#### 知识点

- Go 的 `map` 不是并发安全的，多 goroutine 同时读写会 panic。
- `sync.Mutex`：互斥锁，读写都加同一把锁。
- `sync.RWMutex`：读写锁，读多写少时更合适。
- `sync.Map`：内置并发安全 map，适合读多写少场景。
- `sync.Map` 不能用 `m[key]` 语法，要用 `Load`、`Store`、`Delete`、`Range`。
- `sync.Map` 的 `LoadOrStore` 只保证“加载或存储”原子，不保证后续算术操作原子。

#### 例题

```go
var m sync.Map
m.Store("a", 1)
v, ok := m.Load("a")
m.Delete("a")
m.Range(func(key, value any) bool {
    return true
})
```

问：

1. 为什么普通 `map` 并发读写会 panic？
2. `sync.Map` 适合什么场景？
3. 写多读少时应该选 `sync.Map` 还是 `RWMutex + map`？

#### 例题答案

1. 因为 Go 的 map 内部没有并发保护，多个 goroutine 同时读写会触发运行时检测并 panic。

2. `sync.Map` 适合读多写少、key 相对稳定的并发场景，比如缓存、在线服务列表、连接状态表。

3. 写多读少时更推荐 `RWMutex + map` 或 `Mutex + map`。`sync.Map` 在写多场景下优势不明显，甚至可能更慢。

#### 业务题

实现一个并发安全的计数器：

```go
type Counter struct {
    m sync.Map
}
```

要求：

- `Inc(key string)`：某个 key 计数加 1。
- `Get(key string) int64`：获取某个 key 的计数。
- 写一个测试，启动多个 goroutine 并发调用 `Inc`。

#### 业务题参考答案

```go
package counter

import (
    "sync"
    "sync/atomic"
)

type Counter struct {
    m sync.Map
}

func (c *Counter) Inc(key string) {
    val, loaded := c.m.Load(key)
    if !loaded {
        val, _ = c.m.LoadOrStore(key, new(int64))
    }
    p := val.(*int64)
    atomic.AddInt64(p, 1)
}

func (c *Counter) Get(key string) int64 {
    val, ok := c.m.Load(key)
    if !ok {
        return 0
    }
    return atomic.LoadInt64(val.(*int64))
}
```

> 说明：`sync.Map` 里存的是 `*int64` 指针，配合 `atomic` 对指针指向的值做原子自增，避免 `LoadOrStore` 后再 `Store` 造成的竞态。

测试示例：

```go
package counter

import (
    "sync"
    "testing"
)

func TestCounterConcurrent(t *testing.T) {
    var c Counter
    var wg sync.WaitGroup

    n := 1000
    for i := 0; i < n; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            c.Inc("a")
        }()
    }

    wg.Wait()

    if c.Get("a") != int64(n) {
        t.Fatalf("expected %d, got %d", n, c.Get("a"))
    }
}
```

---

### 14.6.3 errgroup：结构化并发

#### 知识点

- `errgroup.Group` 可以管理一组 goroutine，并返回第一个错误。
- `errgroup.WithContext` 会在任意子任务返回非 nil 错误时取消派生出的 context。
- 子任务必须使用 `errgroup.WithContext` 返回的新 `ctx`，否则取消不会生效。
- `SetLimit(n)` 可以限制最大并发数，避免瞬间启动过多 goroutine。
- 如果多个 goroutine 写同一个 slice 的不同下标，且长度已预分配，通常不需要额外加锁。

#### 例题

```go
g, ctx := errgroup.WithContext(ctx)

g.Go(func() error {
    return fetchProfile(ctx, uid)
})

g.Go(func() error {
    return fetchOrders(ctx, uid)
})

return g.Wait()
```

问：

1. 如果 `fetchProfile` 返回错误，会发生什么？
2. 为什么子任务必须用 `errgroup.WithContext` 返回的 `ctx`？
3. `SetLimit(5)` 的作用是什么？

#### 例题答案

1. `g.Wait()` 会返回第一个非 nil 错误，并且派生出的 context 会被取消。

2. 因为只有这个新 `ctx` 绑定了 errgroup 的取消逻辑。如果子任务继续使用旧 context 或 `context.Background()`，取消信号无法传播。

3. `SetLimit(5)` 表示同一时刻最多运行 5 个子任务，超过时会阻塞，直到有空位。

#### 业务题

实现一个并发拉取用户信息的函数：

```go
func FetchUsers(ctx context.Context, ids []int64) ([]UserInfo, error)
```

要求：

- 最多并发 5 个请求。
- 任意一个请求失败，取消其他请求。
- 结果顺序与 `ids` 顺序一致。

#### 业务题参考答案

```go
package user

import (
    "context"

    "golang.org/x/sync/errgroup"
)

type UserInfo struct {
    ID   int64
    Name string
}

func FetchUsers(ctx context.Context, ids []int64) ([]UserInfo, error) {
    g, ctx := errgroup.WithContext(ctx)
    g.SetLimit(5)

    results := make([]UserInfo, len(ids))

    for i, id := range ids {
        i, id := i, id
        g.Go(func() error {
            info, err := fetchOne(ctx, id)
            if err != nil {
                return err
            }
            results[i] = info
            return nil
        })
    }

    if err := g.Wait(); err != nil {
        return nil, err
    }

    return results, nil
}

func fetchOne(ctx context.Context, id int64) (UserInfo, error) {
    // 模拟：实际项目中可替换为 HTTP/RPC/DB 调用
    return UserInfo{ID: id, Name: "user"}, nil
}
```

测试示例：

```go
package user

import (
    "context"
    "testing"
)

func TestFetchUsers(t *testing.T) {
    ids := []int64{1, 2, 3}
    users, err := FetchUsers(context.Background(), ids)
    if err != nil {
        t.Fatal(err)
    }
    if len(users) != 3 {
        t.Fatalf("expected 3 users, got %d", len(users))
    }
    if users[0].ID != 1 {
        t.Fatalf("expected order preserved")
    }
}
```

---

### 14.6.4 net/http：服务端与客户端

#### 知识点

- `http.HandleFunc` 注册处理函数，`http.ListenAndServe` 启动 HTTP 服务。
- `http.ResponseWriter` 写响应，`*http.Request` 读请求。
- `http.ServeMux` 用于路由。
- `http.Client` 发送请求，`resp.Body` 必须关闭。
- 生产环境建议自定义 `http.Client`，设置超时与连接池参数。

#### 例题

```go
http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("hello"))
})

http.ListenAndServe(":8080", nil)
```

问：

1. `w.Write` 之前可以设置 Header 吗？
2. 为什么 `resp.Body.Close()` 很重要？
3. `http.Get` 和自定义 `http.Client` 有什么区别？

#### 例题答案

1. 可以，但必须在第一次写响应之前设置。一旦开始写响应或调用 `WriteHeader`，Header 就不可再修改。

2. 因为 `resp.Body` 持有底层连接资源。不关闭会导致连接泄漏，长期运行可能耗尽连接或内存。

3. `http.Get` 使用 `http.DefaultClient`，默认没有合理超时。生产服务应自定义 `http.Client`，显式设置 `Timeout` 和连接池参数。

#### 业务题

实现一个健康检查接口和一个外部服务调用函数：

- `GET /health` 返回 `{"status":"ok"}`。
- `CallExternal(url string) ([]byte, error)` 调用外部服务，超时 3 秒。
- 写测试验证 `/health` 返回 JSON。

#### 业务题参考答案

```go
package server

import (
    "context"
    "encoding/json"
    "io"
    "net/http"
    "time"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func CallExternal(url string) ([]byte, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()

    req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
    if err != nil {
        return nil, err
    }

    client := &http.Client{
        Timeout: 3 * time.Second,
    }

    resp, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    return io.ReadAll(resp.Body)
}
```

测试示例：

```go
package server

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func TestHealthHandler(t *testing.T) {
    req := httptest.NewRequest(http.MethodGet, "/health", nil)
    w := httptest.NewRecorder()

    HealthHandler(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d", w.Code)
    }

    var body map[string]string
    if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
        t.Fatal(err)
    }
    if body["status"] != "ok" {
        t.Fatalf("expected ok, got %s", body["status"])
    }
}

func TestCallExternal(t *testing.T) {
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("pong"))
    }))
    defer ts.Close()

    data, err := CallExternal(ts.URL)
    if err != nil {
        t.Fatal(err)
    }
    if strings.TrimSpace(string(data)) != "pong" {
        t.Fatalf("expected pong, got %s", data)
    }
}
```

---

### 14.6.5 os/exec：调用外部命令

#### 知识点

- `exec.Command` 用于执行外部命令。
- `CombinedOutput` 同时获取 stdout 和 stderr；`Output` 只返回 stdout；`Run` 只等待命令结束。
- 调用外部命令时建议用 `exec.CommandContext` 设置超时，避免卡死。
- 不要把用户输入直接拼进命令字符串，避免命令注入。

#### 例题

```go
cmd := exec.Command("git", "rev-parse", "HEAD")
out, err := cmd.CombinedOutput()
```

问：

1. `CombinedOutput` 和 `Output` 有什么区别？
2. 为什么调用外部命令要设置超时？
3. 如何避免命令注入？

#### 例题答案

1. `CombinedOutput` 返回 stdout 和 stderr 合并后的内容；`Output` 只返回 stdout。

2. 外部命令可能阻塞、等待输入、网络超时或子进程异常。如果不设超时，主程序可能被长期卡住。

3. 不要把用户输入直接拼成命令字符串。应该把命令名和参数分开传入 `exec.Command(name, args...)`。

#### 业务题

实现一个获取 Git 当前分支的函数：

```go
func CurrentBranch(dir string) (string, error)
```

要求：

- 使用 `git symbolic-ref --short HEAD`。
- 设置 5 秒超时。
- 写测试验证返回内容不为空。

#### 业务题参考答案

```go
package gitutil

import (
    "context"
    "os/exec"
    "strings"
    "time"
)

func CurrentBranch(dir string) (string, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    cmd := exec.CommandContext(ctx, "git", "symbolic-ref", "--short", "HEAD")
    cmd.Dir = dir

    out, err := cmd.CombinedOutput()
    if err != nil {
        return "", err
    }

    return strings.TrimSpace(string(out)), nil
}
```

测试示例：

```go
package gitutil

import "testing"

func TestCurrentBranch(t *testing.T) {
    branch, err := CurrentBranch(".")
    if err != nil {
        t.Skipf("not a git repo or git not available: %v", err)
    }
    if branch == "" {
        t.Fatal("expected non-empty branch")
    }
}
```

---

### 14.6.6 flag / os：命令行参数与环境变量

#### 知识点

- `flag.String`、`flag.Int`、`flag.Bool` 用于解析命令行参数。
- `flag.Parse()` 必须在读取参数前调用。
- `os.Getenv` 读取环境变量。
- 配置优先级通常是：命令行参数 > 环境变量 > 默认值。

#### 例题

```go
addr := flag.String("addr", ":8080", "listen address")
flag.Parse()

port := os.Getenv("PORT")
```

问：

1. 如果用户没有传 `-addr`，`addr` 的值是什么？
2. `flag.Parse()` 忘记调用会怎样？
3. 为什么配置常采用“命令行 > 环境变量 > 默认值”？

#### 例题答案

1. 会使用默认值 `":8080"`。

2. 命令行参数不会被解析，所有 flag 都会保持默认值。

3. 命令行最灵活，适合临时覆盖；环境变量适合容器、CI、部署环境；默认值保证本地可直接运行。

#### 业务题

实现一个服务配置结构：

```go
type Config struct {
    Addr string
    Env  string
}
```

要求：

- `-addr` 默认 `:8080`。
- `ENV` 环境变量默认 `dev`。
- 写测试验证默认值。

#### 业务题参考答案

```go
package config

import (
    "flag"
    "os"
)

type Config struct {
    Addr string
    Env  string
}

func LoadConfig(args []string) (Config, error) {
    fs := flag.NewFlagSet("app", flag.ContinueOnError)
    addr := fs.String("addr", ":8080", "listen address")
    if err := fs.Parse(args); err != nil {
        return Config{}, err
    }

    env := os.Getenv("ENV")
    if env == "" {
        env = "dev"
    }

    return Config{
        Addr: *addr,
        Env:  env,
    }, nil
}
```

测试示例：

```go
package config

import "testing"

func TestLoadConfigDefaults(t *testing.T) {
    cfg, err := LoadConfig(nil)
    if err != nil {
        t.Fatal(err)
    }
    if cfg.Addr != ":8080" {
        t.Fatalf("expected :8080, got %s", cfg.Addr)
    }
    if cfg.Env == "" {
        t.Fatal("expected non-empty env")
    }
}
```

> 说明：测试环境通常没有设置 `ENV`，因此 `Env` 回落到默认值 `dev`。

---

### 14.6.7 杂项高频库速查（path / regexp / csv / template / rand / hash / slices-maps / testing）

#### 知识点

- `path/filepath`：处理跨平台路径，用 `filepath.Join`，不要手动拼接 `/`。
- `regexp`：正则匹配，适合日志过滤、参数校验。建议用 `regexp.MustCompile` 在包级预编译，避免重复编译。
- `encoding/csv`：读写 CSV，注意首行表头和字段数一致。
- `text/template` / `html/template`：模板渲染，后者会自动转义，适合 Web 输出，防 XSS。
- `math/rand/v2`：`rand.IntN(100)`，Go 1.22+ 全局随机源已自动播种。
- `crypto/rand`：生成安全随机 token（如密钥、Session ID），不要用于性能敏感的普通随机。
- `crypto/sha256` / `hash/fnv`：哈希计算。
- `slices` / `maps`：`slices.Sort`、`slices.Collect(maps.Keys(m))`；Go 1.23 起 `maps.Keys`/`maps.Values` 返回迭代器。
- `testing` / `httptest`：单元测试与 HTTP 接口测试。

#### 例题

```go
// 路径
p := filepath.Join("a", "b", "c.txt")

// 正则
re := regexp.MustCompile(`\d{3}-\d{4}`)
ok := re.MatchString("010-1234")

// 随机与哈希
n := rand.IntN(100)
token := make([]byte, 16)
crypto_rand.Read(token)
hex.EncodeToString(token)
sum := sha256.Sum256([]byte("hello"))

// 迭代器
keys := slices.Collect(maps.Keys(m))
```

问：

1. 为什么 `maps.Keys` 不再直接返回切片？
2. `crypto/rand` 和 `math/rand` 有什么区别？
3. `html/template` 相比 `text/template` 多做了什么？

#### 例题答案

1. Go 1.23 起 `maps.Keys` 返回迭代器（`iter.Seq[K]`），好处是可按需消费、避免一次性构造完整切片造成的额外内存分配；要得到切片用 `slices.Collect`。

2. `math/rand` 是伪随机、速度快，适合打乱、抽样等非安全场景；`crypto/rand` 是密码学安全随机源，适合生成密钥、token、验证码等，但性能较低。

3. `html/template` 会在渲染时根据输出上下文（HTML 文本、属性、JS、URL 等）自动做转义，避免 XSS；`text/template` 不做任何转义，只适合纯文本输出。

#### 业务题

实现一个短码生成 + 校验工具：

```go
func ShortCode() (string, error)
func IsValidPhone(s string) bool
```

要求：

- `ShortCode` 用 `crypto/rand` 生成 8 位十六进制短码。
- `IsValidPhone` 用正则校验手机号：`1` 开头、共 11 位数字。
- 写测试验证正确与错误样例。

#### 业务题参考答案

```go
package idutil

import (
    "crypto/rand"
    "encoding/hex"
    "regexp"
)

var phoneRe = regexp.MustCompile(`^1\d{10}$`)

func ShortCode() (string, error) {
    b := make([]byte, 4) // 4 字节 -> 8 位十六进制
    if _, err := rand.Read(b); err != nil {
        return "", err
    }
    return hex.EncodeToString(b), nil
}

func IsValidPhone(s string) bool {
    return phoneRe.MatchString(s)
}
```

测试示例：

```go
package idutil

import "testing"

func TestShortCodeUnique(t *testing.T) {
    seen := make(map[string]bool)
    for i := 0; i < 100; i++ {
        c, err := ShortCode()
        if err != nil {
            t.Fatal(err)
        }
        if len(c) != 8 {
            t.Fatalf("expected length 8, got %d", len(c))
        }
        if seen[c] {
            t.Fatalf("duplicate short code: %s", c)
        }
        seen[c] = true
    }
}

func TestIsValidPhone(t *testing.T) {
    valid := []string{"13800138000", "19912345678"}
    invalid := []string{"1234567890", "1380013800", "138001380000", "23800138000"}

    for _, s := range valid {
        if !IsValidPhone(s) {
            t.Fatalf("expected valid: %s", s)
        }
    }
    for _, s := range invalid {
        if IsValidPhone(s) {
            t.Fatalf("expected invalid: %s", s)
        }
    }
}
```

---

## 附：一句话速记

- 泛型：**接口做行为抽象，泛型做类型抽象**；能用 `any` 就别加约束，要比较才用 `comparable` / `cmp.Ordered`。
- 时间格式：**2006-01-02 15:04:05** 是模板，不是普通字符串。
- JSON：字段必须大写；金额 / 布尔慎用 `omitempty`；大数组用 `Decoder` 流式读。
- 日志：新项目用 `log/slog` 结构化 JSON 日志。
- 并发：`map` 非并发安全；读多用 `RWMutex`/`sync.Map`，写多用 `Mutex`；批量任务用 `errgroup`。
- HTTP：`resp.Body` 必须 `Close`；生产用带超时的自定义 `Client`。
- 配置：**命令行 > 环境变量 > 默认值**。
- 随机：非安全用 `math/rand`，安全用 `crypto/rand`。
