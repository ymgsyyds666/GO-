# Go 并发 7 大模式 · 架构师专题

用浏览器直接打开 [index.html](index.html) 即可（纯静态，无需服务器）。

| 页面 | 内容 |
|---|---|
| [index.html](index.html) | 总览：OOP 视角、channel 所有权规则、设计 8 问、决策树 |
| [01-worker-pool.html](01-worker-pool.html) | Worker Pool 工作池 |
| [02-pipeline.html](02-pipeline.html) | Pipeline 流水线 |
| [03-fanout-fanin.html](03-fanout-fanin.html) | Fan-out / Fan-in 扇出扇入 |
| [04-first-ordone.html](04-first-ordone.html) | First / Or-Done 竞速与取消 |
| [05-errgroup.html](05-errgroup.html) | Errgroup 任务组 |
| [06-singleflight.html](06-singleflight.html) | Singleflight 合并请求 |
| [07-token-bucket.html](07-token-bucket.html) | Token Bucket 令牌桶 |
| [08-composition.html](08-composition.html) | 组合实战：BFF 聚合 / ETL 导入 / 爬虫 / 通知中心 |
| [09-advanced.html](09-advanced.html) | atomic 与内存模型、-race、测试（synctest）、pprof、反射 |

## 每章结构

X.1 OOP 建模 → X.2 设计 8 问 → X.3 代码（教学版 / 反例 / 生产版）→ X.4 填空练习 Q1–Q3 → X.5 小结

## 练习怎么用

- 填空框里直接输入，点 **检查答案**（或按 Enter）判对错；卡住再点 **显示答案**，每题都附解析和常见坑。
- 代码里 💡 是提示，⚠ / ❌ 是易错点。
- 「复制（含答案）」复制的是已填好答案的完整代码，可以直接运行。
- 章节底部可以「标记本章已掌握」（存在浏览器 localStorage 里）。

## 运行代码

`code/` 目录里是所有练习答案的可运行版本（module `gocp`，Go 1.25）：

```powershell
cd concurrency-patterns/code
$env:GOOS = 'windows'      # 本机 go env 里 GOOS=linux，本地运行要覆盖
$env:GOTOOLCHAIN = 'local'
go run ./p01/q1
go test ./p09/synctest -v
```

修改 HTML 里的代码后，可以重新导出：`node tools/extract.js code`。

> `-race` 需要 cgo + gcc（Windows 上可装 MinGW-w64，并设 `CGO_ENABLED=1`），也可以在 Linux/WSL 中运行。
