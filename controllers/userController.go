package controllers

import (
	"myblog/models/req"
	"myblog/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	service *service.UserService
}

// 构造函数注入，不用每次创建都new一个新的实例
func NewUserController(service *service.UserService) *UserController {
	return &UserController{service: service}
}

// register
func (u *UserController) Register(c *gin.Context) {
	var req req.Register

	// 绑定 JSON 到结构体（自动验证 binding 标签）
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 调用 Service 层处理业务逻辑
	user, err := u.service.CreateUser(req.Name, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"OK": user})
}

// login
func (u *UserController) Login(c *gin.Context) {
	var req req.Login

	// 绑定 JSON 到结构体（自动验证 binding 标签）
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 调用 Service 层处理业务逻辑
	message, err := u.service.Login(req.Name, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"OK": message})
}
