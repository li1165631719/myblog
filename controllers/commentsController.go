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
	// 4. 从请求体获取评论内容
	var req struct {
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求体"})
		return
	}

	// 2. 从认证中间件获取当前用户ID（示例）
	// 实际应从JWT或Session中获取
	claimUserID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "未提供有效的用户认证信息",
		})
		return
	}
	authorID, ok := claimUserID.(uint)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "用户ID类型转换失败",
		})
		return
	}

	// 调用 Service 层处理业务逻辑
	comment, err := cc.service.CreateComment(uint(postID), req.Content, authorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"comment": comment})
}
