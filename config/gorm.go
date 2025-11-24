package config

import (
	"fmt"
	"log"
	"myblog/models"
	"os"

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
}
