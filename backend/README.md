# goserver

基于 Go 标准库 `net/http` 的本地 HTTP 服务骨架，无第三方框架依赖。

## 目录结构

```
.
├── main.go              # 入口：创建 mux、套中间件、启动与优雅关闭
├── handler/             # 路由注册与业务处理
├── middleware/          # 横切逻辑（日志等）
├── response/            # 统一 JSON / 错误响应
├── Makefile             # 常用命令
└── go.mod
```

## 运行

```bash
make run
# 或
go run .
```

默认监听 `:8080`，可用环境变量覆盖：

```powershell
$env:ADDR=":9090"; go run .
```

## 路由

| 方法 | 路径              | 说明                |
| ---- | ----------------- | ------------------- |
| GET  | `/healthz`        | 健康检查，返回 `ok` |
| GET  | `/api/users/{id}` | 按 id 返回用户 JSON |

## 开发命令

```bash
make fmt     # 格式化
make vet     # 静态检查
make check   # fmt + vet + test
make build   # 编译到 bin/goserver.exe
make clean   # 清理产物
```
