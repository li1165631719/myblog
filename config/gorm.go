package config

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"myblog/models"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	// 初始化 GORM + MySQL
	var err error

	// Try DB_DSN first, otherwise build from components
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		user := os.Getenv("DB_USER")
		pass := os.Getenv("DB_PASS")
		host := os.Getenv("DB_HOST")
		port := os.Getenv("DB_PORT")
		name := os.Getenv("DB_NAME")
		if user == "" || pass == "" || host == "" || port == "" || name == "" {
			log.Fatal("Database DSN not provided; set DB_DSN or DB_USER, DB_PASS, DB_HOST, DB_PORT, DB_NAME environment variables")
		}
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, pass, host, port, name)
	}

	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to MySQL:", err)
	}
	fmt.Println("MySQL connected via GORM!")

	// 自动迁移表结构
	DB.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{})

	// 初始化 Gin
	r := gin.Default()

	// 定义路由
	r.GET("/users", getUsers)
	r.POST("/users", createUser)

	// 启动服务器
	r.Run(":8080")
}

// 查询用户列表
func getUsers(c *gin.Context) {
	var users []models.User
	if err := DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Query failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": users})
}

// 创建用户
func createUser(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	if err := DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Create failed"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": user})
}
