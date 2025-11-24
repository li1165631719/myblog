package repository

import (
	"myblog/models"

	"gorm.io/gorm"
)

type CommentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

// 这里可以添加处理 Comment 相关数据库操作的方法
// GetCommentsByPostID 根据文章 ID 获取评论列表
func (repo *CommentRepository) GetCommentsByPostID(postID uint) ([]models.Comment, error) {
	var comments []models.Comment
	if err := repo.db.Where("post_id = ?", postID).Find(&comments).Error; err != nil {
		return nil, err
	}
	return comments, nil
}

// CreateComment 创建新评论
func (repo *CommentRepository) CreateComment(postID uint, content string, authorID uint) (*models.Comment, error) {
	// 实现创建新评论的逻辑
	comment := models.Comment{
		Content: content,
		PostID:  postID,
		UserID:  authorID,
	}
	if err := repo.db.Create(&comment).Error; err != nil {
		return nil, err
	}
	return &comment, nil
}
