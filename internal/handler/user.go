package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/mrwangjq/go-study-202661109/internal/response"
	"github.com/mrwangjq/go-study-202661109/internal/store"
)

// UserHandler 处理用户资源相关的 HTTP 请求。
type UserHandler struct {
	store *store.Store
}

// NewUserHandler 创建用户 handler。
func NewUserHandler(s *store.Store) *UserHandler {
	return &UserHandler{store: s}
}

type createUserRequest struct {
	Name  string `json:"name" binding:"required" example:"Alice"`
	Email string `json:"email" binding:"required,email" example:"alice@example.com"`
}

type updateUserRequest struct {
	Name  string `json:"name" binding:"required" example:"Alice Wang"`
	Email string `json:"email" binding:"required,email" example:"alice.wang@example.com"`
}

// CreateUser 创建一个用户。
// @Summary 创建用户
// @Description 使用 name 和 email 创建一个新用户
// @Tags users
// @Accept json
// @Produce json
// @Param request body createUserRequest true "用户信息"
// @Success 201 {object} response.UserResponse
// @Header 201 {string} Location "新用户资源地址"
// @Failure 400 {object} response.ErrorResponse
// @Router /api/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	user := h.store.Create(req.Name, req.Email)
	c.Header("Location", "/api/users/"+user.ID)
	response.Created(c, user)
}

// ListUsers 返回全部用户。
// @Summary 用户列表
// @Description 返回当前内存中的全部用户
// @Tags users
// @Produce json
// @Success 200 {object} response.UserListResponse
// @Router /api/users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	response.OK(c, h.store.List())
}

// GetUser 根据路径参数 id 返回用户。
// @Summary 用户详情
// @Description 根据用户 ID 查询用户
// @Tags users
// @Produce json
// @Param id path string true "用户 ID" example(user_1)
// @Success 200 {object} response.UserResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	user, ok := h.store.Get(c.Param("id"))
	if !ok {
		response.NotFound(c, "user not found")
		return
	}

	response.OK(c, user)
}

// UpdateUser 全量更新指定用户。
// @Summary 更新用户
// @Description 全量更新指定用户的 name 和 email
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "用户 ID" example(user_1)
// @Param request body updateUserRequest true "用户信息"
// @Success 200 {object} response.UserResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	user, ok := h.store.Update(c.Param("id"), req.Name, req.Email)
	if !ok {
		response.NotFound(c, "user not found")
		return
	}

	response.OK(c, user)
}

// DeleteUser 删除指定用户。
// @Summary 删除用户
// @Description 根据用户 ID 删除用户
// @Tags users
// @Param id path string true "用户 ID" example(user_1)
// @Success 200 {object} response.EmptyResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	if !h.store.Delete(c.Param("id")) {
		response.NotFound(c, "user not found")
		return
	}

	response.Deleted(c)
}
