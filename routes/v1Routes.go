package routes

import (
	"myblog/controllers"
	"myblog/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// 公共路由（无需认证）
	r.GET("/", controllers.HomeHandler)
	r.GET("/ping", controllers.PingHandler)

	// 分组路由（如 /api/v1）
	api := r.Group("/api/v1")
	{
		// 用户相关路由
		user := api.Group("/users")
		{
			user.GET("/", controllers.GetUsers)       // GET /api/v1/users
			user.POST("/", controllers.CreateUser)    // POST /api/v1/users
			user.GET("/:id", controllers.GetUserByID) // GET /api/v1/users/:id
		}

		// 需要认证的路由
		auth := api.Group("/auth").Use(middleware.AuthMiddleware())
		{
			auth.GET("/profile", controllers.GetUsers) // GET /api/v1/auth/profile
		}
	}
}
