package service

import repositories "myblog/repository"

type UserService struct {
	repo *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// GetUserProfile 获取用户详情（业务逻辑）
func (service *UserService) GetUserProfile(id uint) (map[string]interface{}, error) {
	user, err := service.repo.GetUserByID(id)
	if err != nil {
		return nil, err // 传递 Repository 层的错误
	}

	// 业务逻辑：返回部分字段（不返回密码）
	return map[string]interface{}{
		"id":    user.ID,
		"name":  user.Username,
		"email": user.Email,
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
