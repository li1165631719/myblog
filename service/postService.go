package service

import (
	"myblog/models"
	"myblog/repository"
)

type PostService struct {
	repo *repository.PostRepository
}

func NewPostService(repo *repository.PostRepository) *PostService {
	return &PostService{repo: repo}
}

// 这里可以添加处理 Post 相关请求的方法
//- `GET /api/posts` - 获取所有文章列表
//- `GET /api/posts/:id` - 获取特定文章
//- `POST /api/posts` - 创建新文章 (需要认证)
//- `PUT /api/posts/:id` - 更新文章 (需要认证)
//- `DELETE /api/posts/:id` - 删除文章 (需要认证)

// GetAllPosts 获取所有文章列表
func (s *PostService) GetAllPosts() ([]models.Post, error) {
	// 调用 Repository 层获取数据
	posts, err := s.repo.GetAllPosts()
	if err != nil {
		return nil, err
	}
	return posts, nil
}

func (s *PostService) GetPostByID(id uint) (*models.Post, error) {
	// 实现获取特定文章的逻辑
	return s.repo.GetPostByID(id)
}

func (s *PostService) CreatePost(title string, content string, authorID uint) (*models.Post, error) {
	// 实现创建新文章的逻辑
	return s.repo.CreatePost(title, content, authorID)
}

func (s *PostService) UpdatePost(id uint, title string, content string, authorID uint) (*models.Post, error) {
	// 实现更新文章的逻辑
	return s.repo.UpdatePost(id, title, content, authorID)
}

func (s *PostService) DeletePost(id uint) error {
	// 实现删除文章的逻辑
	return s.repo.DeletePost(id)
}
