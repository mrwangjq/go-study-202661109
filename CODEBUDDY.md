# CODEBUDDY.md This file provides guidance to CodeBuddy Code when working with code in this repository.

## 项目概览

Go module：`github.com/mrwangjq/go-study-202661109`，`go 1.27.3`。

这是一个 Gin Web API 学习示例：健康检查 + 用户资源的内存 CRUD，带 Swagger UI。数据只存在进程内存中，重启后清空，ID 重新从 `user_1` 开始。接口文档由 swag 注解生成，Swagger UI 默认开启。

所有接口统一返回 `{code, msg, data}`：

- `10000` 成功，HTTP 200/201，`msg="ok"`
- `10001` 参数错误，HTTP 400
- `10004` 资源不存在，HTTP 404
- 错误响应的 `data` 为 `null`
- DELETE 成功返回 HTTP 200，`data` 为 `null`，不是 204

完整接口表、业务码表和 curl 示例见 `README.md`。

## 常用命令

在仓库根目录执行：

```bash
# 启动服务，默认 :8080
go run ./cmd/api

# 指定端口
ADDR=:9090 go run ./cmd/api

# 构建与检查
go build ./...
go vet ./...

# 全部测试
go test ./...

# 单个测试 / 查看测试名
go test ./internal/server -run TestUserCRUD -v
go test ./internal/server -list .
```

Swagger UI：`http://localhost:8080/swagger/index.html`，原始 spec：`/swagger/doc.json`。

修改 swag 注解或响应包装类型后，必须重新生成 `docs/`：

```bash
GOPROXY=https://goproxy.cn,direct GOSUMDB=sum.golang.google.cn \
  go run github.com/swaggo/swag/cmd/swag@latest init \
  -g cmd/api/main.go -o docs --parseInternal
```

本机没有全局安装 `swag` CLI，所以用 `go run ...@latest`，不要假设 `swag` 在 PATH 中。当前生成的 `docs/docs.go` 依赖 `github.com/swaggo/swag v1.16.6`；升级 CLI 时要确认运行时依赖兼容，否则会出现 `LeftDelim` / `RightDelim` 未知字段的编译错误。

默认 `GOSUMDB` 在该环境下载依赖时曾报 `invalid GOSUMDB` 或 `Bad Gateway`。需要拉取新依赖时，沿用以下命令前缀，不要直接关闭校验：

```bash
GOPROXY=https://goproxy.cn,direct GOSUMDB=sum.golang.google.cn go mod tidy
```

## 架构与分层

请求链路是：

```text
cmd/api/main.go
  → internal/server/router.go
    → internal/handler/*
      → internal/store
      → internal/response
```

- `cmd/api/main.go`：读取 `ADDR`，创建 `store.NewUserStore()`，交给 `server.NewRouter()`；全局 swag 注解和 `docs` 空白导入也在这里。
- `internal/server/router.go`：唯一的路由注册点，包含 `/health`、`/api/users*`、`/swagger/*any`。新增路由应在这里注册，保证入口和测试共用同一套路由。
- `internal/handler`：只做参数绑定、业务调用和响应输出。请求 DTO 和 swag 注解都放在这里。
- `internal/response`：统一响应结构的唯一出口。handler 不应直接调用 `c.JSON` / `c.Status`，应使用 `response.OK/Created/Deleted/BadRequest/NotFound`。
- `internal/response/docs.go`：Swagger 专用的具体包装类型。`Response.Data any` 在 Swagger 2.0 中会丢失结构，所以文档使用 `UserResponse`、`UserListResponse`、`ErrorResponse` 等显式类型。不要给 `any` 类型的 `data` 字段加 `example:"null"`，swag 会解析失败。
- `internal/store`：并发安全的内存存储，`sync.RWMutex` 保护 map，`atomic.Uint64` 生成 ID；`List()` 返回复制切片，避免外部修改内部数据。
- `internal/model`：用户领域类型，字段上的 `example` 标签供 swag 使用。
- `docs/`：`swag init` 生成物，不要手改；改注解后整体重新生成。

## 测试约定

测试集中在 `internal/server/router_test.go`，通过 `httptest` 直接请求 `gin.Engine`，不启动真实端口。测试文件空白导入 `docs` 包来注册 Swagger spec；如果把 `doc.json` 相关断言迁移到别的包，也要保留同样的空白导入，否则会返回 500。

测试同时覆盖：

- 健康检查
- 用户 CRUD 全流程
- 400 参数错误与 404 资源不存在时的业务码
- Swagger UI 与 `doc.json`  definitions

## 工作区注意

当前工作区中旧的 `main.go` 和 `pkg/logger.go` 处于未提交删除状态，这是用户明确选择保留的状态。除非用户明确要求，不要恢复这两个文件，也不要把它们的删除纳入新的提交。
