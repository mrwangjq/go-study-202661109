# go-study-202661109

一个基于 Gin 的 Go Web API demo，提供用户资源的内存版 CRUD 和健康检查。

## 启动服务

```bash
go run ./cmd/api
```

默认监听 `:8080`，可通过环境变量修改：

```bash
ADDR=:9090 go run ./cmd/api
```

## 检查代码

```bash
go vet ./...
go test ./...
```

## 统一响应结构

所有接口均返回 `{code, msg, data}`：

```json
{
  "code": 10000,
  "msg": "ok",
  "data": {}
}
```

业务码：

| code | 含义 | HTTP 状态码 |
| --- | --- | --- |
| 10000 | 成功 | 200 / 201 |
| 10001 | 参数错误 | 400 |
| 10004 | 资源不存在 | 404 |

错误响应的 `data` 恒为 `null`。

## Swagger UI

服务启动后访问 `http://localhost:8080/swagger/index.html`。UI 默认开启，可直接点击 “Try it out” 调用接口验证。

接口定义由代码注解生成，修改注解后重新生成：

```bash
GOPROXY=https://goproxy.cn,direct GOSUMDB=sum.golang.google.cn \
  go run github.com/swaggo/swag/cmd/swag@latest init \
  -g cmd/api/main.go -o docs --parseInternal
```

生成的文档位于 `docs/`（`docs.go`、`swagger.json`、`swagger.yaml`）；也可直接访问 `http://localhost:8080/swagger/doc.json` 查看原始 spec。

## API 接口

| 方法 | 路径 | 说明 | 成功状态码 |
| --- | --- | --- | --- |
| GET | `/health` | 健康检查 | 200 |
| GET | `/api/users` | 用户列表 | 200 |
| POST | `/api/users` | 创建用户 | 201 |
| GET | `/api/users/:id` | 用户详情 | 200 |
| PUT | `/api/users/:id` | 全量更新用户 | 200 |
| DELETE | `/api/users/:id` | 删除用户 | 200 |

请求体格式：

```json
{
  "name": "Alice",
  "email": "alice@example.com"
}
```

创建成功后的响应示例：

```json
{
  "code": 10000,
  "msg": "ok",
  "data": {
    "id": "user_1",
    "name": "Alice",
    "email": "alice@example.com",
    "created_at": "2026-12-14T13:00:00Z",
    "updated_at": "2026-12-14T13:00:00Z"
  }
}
```

错误响应示例：

```json
{
  "code": 10001,
  "msg": "invalid request",
  "data": null
}
```

## curl 示例

```bash
curl http://localhost:8080/health

curl -i -X POST http://localhost:8080/api/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","email":"alice@example.com"}'

curl http://localhost:8080/api/users

curl http://localhost:8080/api/users/user_1

curl -i -X PUT http://localhost:8080/api/users/user_1 \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice Wang","email":"alice.wang@example.com"}'

curl -i -X DELETE http://localhost:8080/api/users/user_1

curl -i http://localhost:8080/api/users/user_1
```

> 数据仅保存在内存中，进程重启后会清空；ID 从 `user_1` 重新开始。
