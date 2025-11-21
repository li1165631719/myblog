package routes

import (
	"myblog/config"
	"myblog/controllers"
	repositories "myblog/repository"
	"myblog/service"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// 初始化数据库连接
	config.InitDB()
	// 初始化 Repository
	repository := repositories.NewUserRepository(config.DB)

	// 分组路由（如 /api/v1）
	api := r.Group("/api/v1")
	{
		// 用户相关路由
		user := api.Group("/users")
		{
			// 1. 初始化依赖（如 UserService）
			userService := service.NewUserService(repository) // 假设已实现
			// 2. 初始化 Controller 并注入依赖
			userCtrl := controllers.NewUserController(userService)
			user.POST("/regist", userCtrl.Register) // POST /api/v1/users

		}

		// 需要认证的路由
		// auth := api.Group("/auth").Use(middleware.AuthMiddleware())
		// {
		// 	auth.GET("/profile", controllers.Register) // GET /api/v1/auth/profile
		// }
	}
}
