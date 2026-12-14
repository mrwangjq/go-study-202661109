package response

import "github.com/mrwangjq/go-study-202661109/internal/model"

// 以下类型仅用于 Swagger 文档，显式声明 data 的具体类型，
// 避免通用 Response 中的 any 在 Swagger 2.0 中丢失结构。

// HealthData 是健康检查接口的 data 部分。
type HealthData struct {
	Status string `json:"status" example:"ok"`
}

// HealthResponse 是健康检查接口的响应。
type HealthResponse struct {
	Code int        `json:"code" example:"10000"`
	Msg  string     `json:"msg" example:"ok"`
	Data HealthData `json:"data"`
}

// UserResponse 是单个用户接口的响应。
type UserResponse struct {
	Code int        `json:"code" example:"10000"`
	Msg  string     `json:"msg" example:"ok"`
	Data model.User `json:"data"`
}

// UserListResponse 是用户列表接口的响应。
type UserListResponse struct {
	Code int          `json:"code" example:"10000"`
	Msg  string       `json:"msg" example:"ok"`
	Data []model.User `json:"data"`
}

// EmptyResponse 是无 data 的成功响应。
type EmptyResponse struct {
	Code int    `json:"code" example:"10000"`
	Msg  string `json:"msg" example:"ok"`
	Data any    `json:"data"`
}

// ErrorResponse 是统一的错误响应。
type ErrorResponse struct {
	Code int    `json:"code" example:"10001"`
	Msg  string `json:"msg" example:"invalid request"`
	Data any    `json:"data"`
}
