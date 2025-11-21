package req

type Register struct {
	Name     string `json:"name" binding:"required"`           // 必填字段
	Email    string `json:"email" binding:"required,email"`    // 必填 + 邮箱格式验证
	Password string `json:"password" binding:"required,min=6"` // 最小长度 6
}
