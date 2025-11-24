package service

import (
	"errors"
	"myblog/models/vo"
	repositories "myblog/repository"
	"os"
	"time"

	"github.com/dgrijalva/jwt-go"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// 创建一个user对象
func (service *UserService) CreateUser(userName string, email string, password string) (*vo.UserDTO, error) {

	//对密码进行加密存储
	if len(password) > 72 {
		return nil, errors.New("password length exceeds 72 characters")
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	user, err := service.repo.SaveUser(userName, email, string(hashedPassword))
	if err != nil {
		return nil, err // 传递 Repository 层的错误
	}

	// 业务逻辑：返回部分字段（不返回密码）
	return &vo.UserDTO{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	}, nil
}

// 创建一个user对象
func (service *UserService) Login(userName string, password string) (map[string]interface{}, error) {
	user, err := service.repo.GetUserByUserName(userName)
	if err != nil {
		return nil, err // 传递 Repository 层的错误
	}

	//验证密码是否正确
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, err // 密码不匹配
	}

	// 生成 JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":       user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"message": "Login successful",
		"token":   tokenString,
	}, nil
}

// GetAllUserProfiles 获取所有用户（业务逻辑）
func (service *UserService) GetAllUserProfiles() ([]map[string]interface{}, error) {
	users, err := service.repo.GetAllUsers()
	if err != nil {
		return nil, err
	}

	// 转换数据格式（不返回密码）
	var profiles []map[string]interface{}
	for _, user := range users {
		profiles = append(profiles, map[string]interface{}{
			"id":    user.ID,
			"name":  user.Username,
			"email": user.Email,
		})
	}
	return profiles, nil
}
