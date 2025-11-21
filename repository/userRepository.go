package repositories

import (
	"myblog/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// GetUserByID 根据 ID 查询用户
func (repo *UserRepository) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	if err := repo.db.First(&user, id).Error; err != nil {
		return nil, err // 返回 GORM 错误（如 gorm.ErrRecordNotFound）
	}
	return &user, nil
}

// GetAllUsers 查询所有用户
func (repo *UserRepository) GetAllUsers() ([]models.User, error) {
	var users []models.User
	if err := repo.db.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}
