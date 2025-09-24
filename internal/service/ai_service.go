package service

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"AiChat.com/config"
	"AiChat.com/model"
)

// 定义请求体结构
type ChatRequest struct {
	Messages []model.AiMessage `json:"messages"`
	Model    string            `json:"model"`
	Stream   bool              `json:"stream"`
}

// 发送流式请求到七牛云AI推理服务
// 注意：参数从 prompt string 改为 messages []model.AiMessage，接收完整对话历史
func SendStreamRequest(messages []model.AiMessage) (chan *model.StreamResponse, error) {
	aiCfg := config.InitConfig()
	if aiCfg.Key == "" || aiCfg.Url == "" || aiCfg.Model == "" {
		return nil, fmt.Errorf("AI配置不完整")
	}

	// 直接使用传入的对话历史构建请求体（不再硬编码单条消息）
	reqBody := ChatRequest{
		Messages: messages, // 现在 messages 是函数参数，已定义
		Model:    aiCfg.Model,
		Stream:   true,
	}
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("请求体序列化失败: %v", err)
	}

	// 3. 创建POST请求
	req, err := http.NewRequest("POST", aiCfg.Url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	// 4. 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+aiCfg.Key) // 携带密钥

	// 5. 发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %v", err)
	}

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("请求失败，状态码: %d", resp.StatusCode)
	}

	// 6. 处理流式响应（通过channel返回逐行数据）
	resultChan := make(chan *model.StreamResponse)
	go func() {
		defer resp.Body.Close()
		defer close(resultChan)

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data: ") {
				data := strings.TrimPrefix(line, "data: ")
				if data == "[DONE]" {
					break
				}

				var streamResp model.StreamResponse
				if err := json.Unmarshal([]byte(data), &streamResp); err != nil {
					// 可返回错误信息（或单独用error channel）
					resultChan <- &model.StreamResponse{
						ID:     "error",
						Object: "parse_error",
					}
					continue
				}

				resultChan <- &streamResp // 发送完整结构体
			}
		}

		if err := scanner.Err(); err != nil {
			resultChan <- &model.StreamResponse{
				ID:     "error",
				Object: "scan_error",
			}
		}
	}()

	return resultChan, nil

}
