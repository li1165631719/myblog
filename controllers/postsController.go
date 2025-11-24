package controllers

import (
	"errors"
	"myblog/models/req"
	"myblog/repository"
	"myblog/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PostController struct {
	service *service.PostService
}

// 构造函数注入，不用每次创建都new一个新的实例
func NewPostController(service *service.PostService) *PostController {
	return &PostController{service: service}
}

// 这里可以添加处理 Post 相关请求的方法
//- `GET /api/posts` - 获取所有文章列表
//- `GET /api/posts/:id` - 获取特定文章
//- `POST /api/posts` - 创建新文章 (需要认证)
//- `PUT /api/posts/:id` - 更新文章 (需要认证)
//- `DELETE /api/posts/:id` - 删除文章 (需要认证)

// GetAllPosts 获取所有文章列表
func (p *PostController) GetAllPosts(c *gin.Context) {
	// 调用 Service 层处理业务逻辑
	posts, err := p.service.GetAllPosts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"posts": posts})
}

// getPostById 获取特定文章
func (p *PostController) GetPostById(c *gin.Context) {
	// 1. 从URL参数获取ID
	idStr := c.Param("id")
	if idStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少文章ID参数"})
		return
	}

	// 2. 转换ID类型
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的文章ID格式"})
		return
	}
	// 调用 Service 层处理业务逻辑
	posts, err := p.service.GetPostByID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":    id,
		"posts": posts,
	})
}

// CreatePost 创建新文章
func (p *PostController) CreatePost(c *gin.Context) {
	var req req.CreatePost
	// 绑定 JSON 到结构体（自动验证 binding 标签）
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// 实现创建新文章的逻辑
	// 调用 Service 层处理业务逻辑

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
	posts, err := p.service.CreatePost(req.Title, req.Content, authorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"posts": posts})
}

// UpdatePost 更新文章
func (p *PostController) UpdatePost(c *gin.Context) {
	// 实现更新文章的逻辑
	// 1. 绑定请求体并验证
	var input req.CreatePost
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "参数验证失败: " + err.Error(),
		})
		return
	}

	// 1. 从URL参数获取ID
	idStr := c.Param("id")
	if idStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少文章ID参数"})
		return
	}

	// 2. 转换ID类型
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的文章ID格式"})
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

	// 3. 调用Service层创建文章
	createdPost, err := p.service.UpdatePost(uint(id), input.Title, input.Content, authorID)
	if err != nil {
		// 区分处理不同错误类型
		if errors.Is(err, repository.ErrDuplicateTitle) { // 假设的自定义错误
			c.JSON(http.StatusConflict, gin.H{
				"error": "文章标题已存在",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "文章创建失败: " + err.Error(),
		})
		return
	}

	// 4. 返回成功响应（使用201状态码）
	c.JSON(http.StatusCreated, gin.H{
		"post": createdPost, // 单数形式
		// 可选：添加Location头指向新资源
		// "location": fmt.Sprintf("/posts/%d", createdPost.ID),
	})
}

// DelPost 删除文章
func (p *PostController) DelPost(c *gin.Context) {
	// 实现删除文章的逻辑
	// 1. 从URL参数获取ID
	idStr := c.Param("id")
	if idStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少文章ID参数"})
		return
	}

	// 2. 转换ID类型
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的文章ID格式"})
		return
	}
	// 调用 Service 层处理业务逻辑
	err = p.service.DeletePost(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":      id,
		"message": "删除成功",
	})
}
