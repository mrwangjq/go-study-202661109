// @title Go Web API Demo
// @version 1.0
// @description 基于 Gin 的用户 CRUD 学习示例
// @BasePath /
// @schemes http
package main

import (
	"log"
	"os"

	_ "github.com/mrwangjq/go-study-202661109/docs"
	"github.com/mrwangjq/go-study-202661109/internal/server"
	"github.com/mrwangjq/go-study-202661109/internal/store"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	router := server.NewRouter(store.NewUserStore())

	log.Printf("listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}
