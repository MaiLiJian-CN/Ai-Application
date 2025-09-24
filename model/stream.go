package model

// StreamResponse 流式响应顶层结构
type StreamResponse struct {
	ID      string   `json:"id"`      // 响应唯一标识
	Object  string   `json:"object"`  // 对象类型，如 "chat.completion.chunk"
	Created int64    `json:"created"` // 创建时间戳（Unix时间）
	Model   string   `json:"model"`   // 使用的模型，如 "deepseek-v3"
	Choices []Choice `json:"choices"` // 生成结果数组
}

// Choice 响应中的选项结构（流式返回的内容片段）
type Choice struct {
	Index        int    `json:"index"`         // 选项索引（通常为0）
	Delta        Delta  `json:"delta"`         // 增量内容（本次返回的片段）
	FinishReason *string `json:"finish_reason"` // 结束原因（null表示未结束，可能为"stop"等）
}

// Delta 增量内容结构（包含实际生成的文本片段）
type Delta struct {
	Content *string `json:"content"` // 生成的文本内容（可能为null，如开始/结束时）
}