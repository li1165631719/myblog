package vo

type UserDTO struct {
	ID       uint   `json:"id"`
	Username string `json:"name"`
	Email    string `json:"email"`
	// 其他需要返回的字段...
}
