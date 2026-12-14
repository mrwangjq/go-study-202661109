package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/mrwangjq/go-study-202661109/internal/response"
)

type healthData struct {
	Status string `json:"status" example:"ok"`
}

// Health 返回服务健康状态。
// @Summary 健康检查
// @Description 检查服务是否正常运行
// @Tags health
// @Produce json
// @Success 200 {object} response.HealthResponse
// @Router /health [get]
func Health(c *gin.Context) {
	response.OK(c, healthData{Status: "ok"})
}
