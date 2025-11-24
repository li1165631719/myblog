package req

// CreatePostInput 定义请求体结构
type CreatePost struct {
	Title   string `json:"title" binding:"required,max=100"`
	Content string `json:"content" binding:"required"`
	// 注意：AuthorID 不应从客户端接收，应从JWT中获取
}
