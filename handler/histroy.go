package handler

import (
	"encoding/json"
	"fmt"

	"AiChat.com/config"
	"AiChat.com/model"
)

// GetChatHistory 根据对话ID从Redis获取完整聊天记录
// id: 对话唯一标识（与存储时的uuid对应）
// 返回值:
//   []model.Message: 聊天记录列表（按时间顺序排列）
//   error: 操作过程中的错误（如Redis连接失败、反序列化失败等）
func GetChatHistory(id string) ([]model.Message, error) {
	// 1. 构造Redis中的键（与存储时保持一致）
	key := fmt.Sprintf("chat:history:%s", id)

	// 2. 从Redis获取所有消息（LRANGE命令获取列表全部元素）
	// 0表示第一个元素，-1表示最后一个元素（即获取所有）
	msgStrs, err := config.Rdb.LRange(config.Ctx, key, 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("获取历史记录失败: %v", err)
	}

	// 3. 反序列化消息列表（JSON字符串 -> model.Message）
	messages := make([]model.Message, 0, len(msgStrs))
	for _, msgStr := range msgStrs {
		var msg model.Message
		if err := json.Unmarshal([]byte(msgStr), &msg); err != nil {
			// 忽略单条格式错误的消息，继续处理其他消息
			fmt.Printf("忽略无效消息（ID: %s）: %v\n", id, err)
			continue
		}
		messages = append(messages, msg)
	}

	return messages, nil
}
