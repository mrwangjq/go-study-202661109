package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	// CodeOK 表示业务成功。
	CodeOK = 10000
	// CodeBadRequest 表示请求参数错误。
	CodeBadRequest = 10001
	// CodeNotFound 表示资源不存在。
	CodeNotFound = 10004

	msgOK = "ok"
)

// Response 是所有接口统一使用的响应结构。
type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

// OK 返回 HTTP 200 的成功响应。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{
		Code: CodeOK,
		Msg:  msgOK,
		Data: data,
	})
}

// Created 返回 HTTP 201 的成功响应。
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, Response{
		Code: CodeOK,
		Msg:  msgOK,
		Data: data,
	})
}

// Deleted 返回删除成功的响应，data 为 null。
func Deleted(c *gin.Context) {
	OK(c, nil)
}

// BadRequest 返回 HTTP 400 的参数错误响应。
func BadRequest(c *gin.Context, msg string) {
	c.JSON(http.StatusBadRequest, Response{
		Code: CodeBadRequest,
		Msg:  msg,
		Data: nil,
	})
}

// NotFound 返回 HTTP 404 的资源不存在响应。
func NotFound(c *gin.Context, msg string) {
	c.JSON(http.StatusNotFound, Response{
		Code: CodeNotFound,
		Msg:  msg,
		Data: nil,
	})
}
