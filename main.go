package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/library-management-system/config"
	"github.com/library-management-system/routes"
)

func main() {
	// 加载环境变量
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using default environment variables")
	}

	// 初始化数据库
	db, err := config.InitDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 设置路由
	r := routes.SetupRouter(db)

	// 获取端口，如果环境变量中没有设置，则使用默认端口8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 启动服务器
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}