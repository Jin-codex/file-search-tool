\# Go 命令行文件检索工具



基于 Go 标准库实现的轻量级文件关键词检索工具，支持递归遍历目录、匹配关键词并输出文件路径与行号。



\## 技术栈



\- Go 标准库：`os`、`filepath`、`bufio`、`flag`、`io/fs`



\## 功能



\- 通过 `-path` 指定搜索目录（默认当前目录）

\- 通过 `-keyword` 指定搜索关键词

\- 使用 `filepath.WalkDir` 递归遍历目录

\- 使用 `bufio.Scanner` 流式逐行读取，自定义 Buffer 支持超长行

\- 统一处理文件权限不足、文件不存在等异常



\## 运行方式



```bash

go run main.go -path . -keyword "package"

```



\## 运行测试



```bash

go test ./...

```



\## 输出示例



```text

main.go:1

main\_test.go:1

```

