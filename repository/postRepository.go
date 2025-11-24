package repository

import (
	"errors"
	"fmt"
	"myblog/models"

	"gorm.io/gorm"
)

type PostRepository struct {
	db *gorm.DB
}

// 定义自定义错误类型（推荐方式1：使用基本错误类型）
var (
	ErrDuplicateTitle = errors.New("文章标题已存在")
)

func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{db: db}
}

// 这里可以添加处理 Post 相关数据库操作的方法
// GetAllPosts 获取所有文章列表
func (repo *PostRepository) GetAllPosts() ([]models.Post, error) {
	var posts []models.Post
	if err := repo.db.Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

// GetPostByID 根据 ID 获取特定文章
func (repo *PostRepository) GetPostByID(id uint) (*models.Post, error) {
	// 实现获取特定文章的逻辑
	var post *models.Post
	if err := repo.db.Find(&post, id).Error; err != nil {
		return nil, err
	}
	return post, nil
}

// CreatePost 创建新文章
func (repo *PostRepository) CreatePost(title string, content string, authorID uint) (*models.Post, error) {

	// 1. 先查询现有文章（验证存在性并获取当前数据）
	bool, _ := repo.ExistsByTitle(title)
	if bool {
		return nil, ErrDuplicateTitle // 记录不存在时会返回错误
	}
	// 实现创建新文章的逻辑
	post := models.Post{
		Title:   title,
		Content: content,
		UserID:  authorID,
	}
	if err := repo.db.Create(&post).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

// 或者返回是否存在（更常用）
func (r *PostRepository) ExistsByTitle(title string) (bool, error) {
	var count int64
	err := r.db.Model(&models.Post{}).
		Where("title = ?", title).
		Count(&count).
		Error
	return count > 0, err
}

// UpdatePost 更新文章
func (repo *PostRepository) UpdatePost(id uint, title string, content string, authorID uint) (*models.Post, error) {
	// 1. 先查询现有文章（验证存在性并获取当前数据）
	var existingPost models.Post
	if err := repo.db.First(&existingPost, id).Error; err != nil {
		return nil, err // 记录不存在时会返回错误
	}

	// 2. 验证作者权限（可选的安全检查）
	if existingPost.UserID != authorID {
		return nil, fmt.Errorf("无权修改他人文章")
	}

	// 3. 创建更新数据（只更新需要的字段）
	updateData := map[string]interface{}{
		"Title":   title,
		"Content": content,
	}

	// 4. 执行更新
	if err := repo.db.Model(&existingPost).Updates(updateData).Error; err != nil {
		return nil, err
	}

	// 5. 返回更新后的完整记录
	repo.db.First(&existingPost, id) // 重新查询获取最新数据
	return &existingPost, nil
}

// DeletePost 删除文章
func (repo *PostRepository) DeletePost(id uint) error {
	// 1. 先查询现有文章（验证存在性并获取当前数据）
	var existingPost models.Post
	if err := repo.db.First(&existingPost, id).Error; err != nil {
		return fmt.Errorf("文章不存在，无法删除") // 记录不存在时会返回错误
	}
	return repo.db.Delete(&models.Post{}, id).Error
}
