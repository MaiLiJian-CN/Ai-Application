package model

// AiStruct 配置结构体（保持不变）
type AiStruct struct {
	Key   string `yaml:"key"`
	Model string `yaml:"model"`
	Url   string `yaml:"url"`
}

// AiMessage 聊天消息结构体（新增，用于请求体）
type AiMessage struct {
	Role    string `json:"role"`    // 首字母大写，允许序列化
	Content string `json:"content"` // 注意：原问题中content是字符串，这里调整为string（非切片）
}