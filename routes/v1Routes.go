package routes

import (
	"myblog/config"
	"myblog/controllers"
	"myblog/middleware"
	"myblog/repository"
	"myblog/service"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// 初始化数据库连接
	config.InitDB()

	// 分组路由（如 /api/v1）
	api := r.Group("/api/v1")
	{
		// 用户相关路由
		user := api.Group("/users")
		{
			// 0、初始化 Repository
			repository := repository.NewUserRepository(config.DB)
			// 1. 初始化依赖（如 UserService）
			userService := service.NewUserService(repository) // 假设已实现
			// 2. 初始化 Controller 并注入依赖
			userCtrl := controllers.NewUserController(userService)
			user.POST("/regist", userCtrl.Register) // POST /api/v1/users
			user.POST("/login", userCtrl.Login)
		}

		// 文章相关路由
		posts := api.Group("/posts")
		{
			// 0、初始化 Repository
			repository := repository.NewPostRepository(config.DB)
			// 1. 初始化依赖（如 UserService）
			postsService := service.NewPostService(repository) // 假设已实现
			// 2. 初始化 Controller 并注入依赖
			postCtrl := controllers.NewPostController(postsService)
			posts.GET("/", postCtrl.GetAllPosts)    // 获取所有文章列表
			posts.GET("/:id", postCtrl.GetPostById) //获取特定文章
			//需要认证的路由
			posts.POST("/", middleware.AuthMiddleware(), postCtrl.CreatePost)   //创建新文章(需要认证)
			posts.PUT("/:id", middleware.AuthMiddleware(), postCtrl.UpdatePost) //更新文章(需要认证)
			posts.DELETE("/:id", middleware.AuthMiddleware(), postCtrl.DelPost) //删除文章(需要认证)
		}

		// 评论相关路由
		comments := api.Group("/comments/post")
		{
			// 0、初始化 Repository
			repository := repository.NewCommentRepository(config.DB)
			// 1. 初始化依赖（如 UserService）
			commentsService := service.NewCommentsService(repository) // 假设已实现
			// 2. 初始化 Controller 并注入依赖
			postCtrl := controllers.NewCommentsController(commentsService)
			comments.GET("/:post_id", postCtrl.GetCommentsByPostID) // 获取文章的评论列表
			//需要认证的路由
			comments.POST("/:post_id", middleware.AuthMiddleware(), postCtrl.CreateComment) // 创建评论(需要认证)
		}
	}
}
