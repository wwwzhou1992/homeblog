package main

import (
	"log"

	"blog-backend/config"
	"blog-backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// 设置Gin为发布模式
	gin.SetMode(gin.ReleaseMode)

	// 初始化路由
	router := gin.Default()

	// 初始化数据库
	config.ConnectDatabase()

	// 设置路由
	routes.SetupRoutes(router)

	// 启动服务器
	log.Println("Server starting on port 8081...")
	err := router.Run(":8081")
	if err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
