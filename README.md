# GO-
GO从入门到大师之路

## 环境

- Go 1.27.4 windows/amd64
- 安装位置：`%LOCALAPPDATA%\Programs\Go\go`（已加入用户 PATH，重开终端生效）
- 已配置 `GOPROXY=https://goproxy.cn,direct`、`GO111MODULE=on`

## 本目录编译指令

### 1.base/1.0-map：多个独立示例

目录内每个 `.go` 都是独立的 `main` 包，不能整目录编译，需指定文件：

```powershell
cd 1.base\1.0-map
go run 1.go
go run "11 copy.go"
go build -o 1.exe 1.go; .\1.exe
```

### 1.base/1.map-：空占位

`1.go`、`2.go` 目前为空文件，暂无编译内容。

### go-architect-30d/code：模块 example.com/gocode

各子目录是独立的 `main` 包：

```powershell
cd go-architect-30d\code
go run ./basics
go run ./concurrency
go run ./llm
go run ./ocr
go run ./web

go build -o basics.exe .\basics   # 编译单个
go build ./...                    # 全量编译检查
go vet ./...                      # 静态检查
```

## 常用 Go 命令

| 命令 | 说明 |
| --- | --- |
| `go version` | 查看版本 |
| `go env` | 查看环境配置 |
| `go mod init 模块名` | 初始化模块 |
| `go mod tidy` | 整理依赖 |
| `go run .` | 编译并运行当前包 |
| `go run 文件名.go` | 运行单个文件 |
| `go build -o 输出名.exe .` | 编译当前包 |
| `go test ./...` | 运行全部测试 |
| `gofmt -w .` | 格式化代码 |
