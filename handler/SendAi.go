package handler

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"AiChat.com/config"
	"AiChat.com/model"
)

// 移除原有的mu和MessageMap全局变量

// StreamCallback 流式响应回调函数，用于将实时内容传递给前端
type StreamCallback func(content string, done bool)

// TestAi 测试函数
func GetChat(id string, role string, con string) {
	PostAI(id, role, con, func(content string, done bool) {
		fmt.Print(content)
		if done {
			fmt.Println("\n===== 终端测试：流式响应结束 =====")
		}
	})
}

// PostAI 发送AI请求并处理流式响应
// PostAI 发送AI请求并处理流式响应（修改版：累积AI回答后一次性存储）
func PostAI(id string, role string, con string, callback StreamCallback) {
	if callback == nil {
		fmt.Println("回调函数不能为空")
		return
	}

	// 1. 存储用户消息（即时存储，无需累积）
	messages, err := SetMessages(id, role, con)
	if err != nil {
		callback("", true)
		fmt.Printf("获取对话历史失败: %v\n", err)
		return
	}

	// 2. 构建并发送AI请求
	url := config.Cfg.Url
	key := config.Cfg.Key
	if url == "" || key == "" {
		callback("", true)
		fmt.Println("配置错误：URL或Key为空")
		return
	}

	aiReq, err := SetAiRequest(messages)
	if err != nil {
		callback("", true)
		fmt.Printf("构建请求失败: %v\n", err)
		return
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(aiReq))
	if err != nil {
		callback("", true)
		fmt.Printf("创建请求失败: %v\n", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	client := &http.Client{
		Timeout: 60 * time.Second, // 延长超时时间，适应长对话
	}
	resp, err := client.Do(req)
	if err != nil {
		callback("", true)
		fmt.Printf("发送请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		callback("", true)
		fmt.Printf("请求失败，状态码: %d, 详情: %s\n", resp.StatusCode, string(errBody))
		return
	}

	// 3. 处理流式响应：累积AI回答片段
	var aiFullContent strings.Builder // 用于拼接AI的完整回答
	var isStored bool = false         // 标记是否已存储，防止重复写入
	reader := bufio.NewReader(resp.Body)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				// 读取到结尾，检查是否有未存储的AI内容
				if !isStored && aiFullContent.Len() > 0 {
					_, _ = SetMessages(id, "assistant", aiFullContent.String())
					isStored = true // 标记为已存储
				}
				callback("", true)
				break
			}
			// 读取错误时，尝试存储已累积的内容
			if !isStored && aiFullContent.Len() > 0 {
				_, _ = SetMessages(id, "assistant", aiFullContent.String())
				isStored = true // 标记为已存储
			}
			fmt.Printf("读取响应失败: %v\n", err)
			callback("", true)
			break
		}

		line = strings.TrimPrefix(line, "data: ")
		line = strings.TrimSpace(line)

		// 4. 检测AI回答结束标识
		if line == "[DONE]" {
			// 流式结束，存储完整AI回答（仅当未存储过）
			if !isStored && aiFullContent.Len() > 0 {
				_, err := SetMessages(id, "assistant", aiFullContent.String())
				if err != nil {
					fmt.Printf("存储AI完整回答失败: %v\n", err)
				}
				isStored = true // 标记为已存储
			}
			callback("", true)
			break
		}

		// 5. 解析流式响应，累积AI回答片段
		var streamResp model.StreamResponse
		if err := json.Unmarshal([]byte(line), &streamResp); err != nil {
			continue
		}

		for _, choice := range streamResp.Choices {
			// 提取文本片段并推送给前端
			if choice.Delta.Content != nil && *choice.Delta.Content != "" {
				content := *choice.Delta.Content
				callback(content, false)       // 实时推送给前端
				aiFullContent.WriteString(content) // 累积到完整内容中
			}

			// 处理非流式结束标识（如FinishReason不为空）
			if choice.FinishReason != nil {
				if !isStored && aiFullContent.Len() > 0 {
					_, err := SetMessages(id, "assistant", aiFullContent.String())
					if err != nil {
						fmt.Printf("存储AI完整回答失败: %v\n", err)
					}
					isStored = true // 标记为已存储
				}
			}
		}
	}
}


// SetMessages 向Redis添加消息并返回完整对话历史
func SetMessages(id string, role string, con string) ([]model.Message, error) {
	newMsg := model.Message{
		Role:    role,
		Content: con,
	}

	msgJSON, err := json.Marshal(newMsg)
	if err != nil {
		return nil, fmt.Errorf("消息序列化失败: %v", err)
	}

	key := fmt.Sprintf("chat:history:%s", id)
	err = config.Rdb.RPush(config.Ctx, key, string(msgJSON)).Err()
	if err != nil {
		return nil, fmt.Errorf("Redis存储消息失败: %v", err)
	}

	// 可选：设置过期时间（如24小时）
	_ = config.Rdb.Expire(config.Ctx, key, 24*time.Hour).Err()

	msgStrs, err := config.Rdb.LRange(config.Ctx, key, 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("Redis读取历史失败: %v", err)
	}

	messages := make([]model.Message, 0, len(msgStrs))
	for _, str := range msgStrs {
		var msg model.Message
		if err := json.Unmarshal([]byte(str), &msg); err != nil {
			continue
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

// SetAiRequest 构建AI请求的JSON体
func SetAiRequest(messages []model.Message) ([]byte, error) {
	requestBody := model.ChatRequest{
		Messages: messages,
		Model:    config.Cfg.Model,
		Stream:   true,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		fmt.Printf("JSON序列化失败: %v\n", err)
		return nil, err
	}

	return jsonBody, nil
}
