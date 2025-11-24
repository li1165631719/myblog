package service

import (
	"myblog/models"
	"myblog/repository"
)

type CommentsService struct {
	repo *repository.CommentRepository
}

func NewCommentsService(repo *repository.CommentRepository) *CommentsService {
	return &CommentsService{repo: repo}
}

// GetCommentsByPostID 根据文章 ID 获取评论列表
func (s *CommentsService) GetCommentsByPostID(postID uint) ([]models.Comment, error) {
	// 调用 Repository 层获取数据
	comments, err := s.repo.GetCommentsByPostID(postID)
	if err != nil {
		return nil, err
	}
	return comments, nil
}

// CreateComment 创建新评论
func (s *CommentsService) CreateComment(postID uint, content string, authorID uint) (*models.Comment, error) {
	// 实现创建新评论的逻辑
	return s.repo.CreateComment(postID, content, authorID)
}
