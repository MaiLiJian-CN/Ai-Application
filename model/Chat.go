package model


// 请求体结构
type ChatRequest struct {
	Messages []Message `json:"messages"`
	Model    string    `json:"model"`
	Stream   bool      `json:"stream"`
}

// 消息结构
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

//AI SET ROLE MODEL
type Role struct {
  ID          string // 角色唯一标识
  Name        string // 角色名称
  Description string // 角色描述（背景、性格等）
  CreateTime  int64  // 创建时间戳
}