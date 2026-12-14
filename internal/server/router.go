package server

import (
	"github.com/gin-gonic/gin"
	"github.com/mrwangjq/go-study-202661109/internal/handler"
	"github.com/mrwangjq/go-study-202661109/internal/store"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// NewRouter 构建并注册全部路由。
func NewRouter(s *store.Store) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	userHandler := handler.NewUserHandler(s)

	router.GET("/health", handler.Health)

	api := router.Group("/api")
	api.GET("/users", userHandler.ListUsers)
	api.POST("/users", userHandler.CreateUser)
	api.GET("/users/:id", userHandler.GetUser)
	api.PUT("/users/:id", userHandler.UpdateUser)
	api.DELETE("/users/:id", userHandler.DeleteUser)

	router.GET("/swagger/*any",
		ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/swagger/doc.json")))

	return router
}
