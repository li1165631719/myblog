package controllers

import (
	"myblog/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CommentsController struct {
	service *service.CommentsService
}

// 构造函数注入，不用每次创建都new一个新的实例
func NewCommentsController(service *service.CommentsService) *CommentsController {
	return &CommentsController{service: service}
}

// GetCommentsByPostID 根据文章 ID 获取评论列表
func (cc *CommentsController) GetCommentsByPostID(c *gin.Context) {
	// 1. 从URL参数获取post_id
	postIDStr := c.Param("post_id")
	if postIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少文章ID参数"})
		return
	}
	// 2. 转换post_id类型
	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的文章ID格式"})
		return
	}
	// 调用 Service 层处理业务逻辑
	comments, err := cc.service.GetCommentsByPostID(uint(postID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"comments": comments})
}

// CreateComment 创建新评论
func (cc *CommentsController) CreateComment(c *gin.Context) {
	// 1. 从URL参数获取post_id
	postIDStr := c.Param("post_id")
	if postIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少文章ID参数"})
		return
	}
	// 2. 转换post_id类型
	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的文章ID格式"})
		return
	}
	// 3. 从请求体获取评论内容
	var req struct {
		Content  string `json:"content"`
		AuthorID uint   `json:"author_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求体"})
		return
	}
	// 调用 Service 层处理业务逻辑
	comment, err := cc.service.CreateComment(uint(postID), req.Content, req.AuthorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"comment": comment})
}
