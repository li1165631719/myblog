package req

type Login struct {
	Name     string `json:"name" binding:"required"`           // 必填字段
	Password string `json:"password" binding:"required,min=6"` // 最小长度 6
}
