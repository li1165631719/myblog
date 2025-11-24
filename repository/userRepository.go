package repository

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
func (repo *UserRepository) SaveUser(userName string, email string, password string) (*models.User, error) {
	user := models.User{
		Username: userName,
		Email:    email,
		Password: password,
	}

	if err := repo.db.Create(&user).Error; err != nil {
		return nil, err // 返回 GORM 错误（如 gorm.ErrRecordNotFound）
	}
	return &user, nil
}

// GetUserByID 根据 ID 查询用户
func (repo *UserRepository) GetUserByUserName(userName string) (*models.User, error) {
	var user models.User
	if err := repo.db.Where("user_name = ?", userName).First(&user).Error; err != nil {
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
