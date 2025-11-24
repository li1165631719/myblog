package main

import (
	"log"
	"myblog/routes"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	r := gin.Default()

	// 1. 加载 .env 文件
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// 2. 设置 Gin 运行模式
	ginMode := os.Getenv("GIN_MODE")
	if ginMode == "" {
		ginMode = gin.DebugMode // 默认 debug 模式
	}
	gin.SetMode(ginMode)
	// 注册路由
	routes.SetupRoutes(r)
	// for _, route := range r.Routes() {
	// 	fmt.Println(route.Method, route.Path)
	// }

	// 启动服务器
	r.Run(":8080") // 默认 0.0.0.0:8080
}
