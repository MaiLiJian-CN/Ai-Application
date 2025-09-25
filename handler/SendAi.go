package handler

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"AiChat.com/model"
)

var (
	mu         sync.RWMutex        // 读写锁，优化读多写少场景
	MessageMap map[string][]model.Message // 存储对话历史

)

// 初始化函数，确保map被正确初始化
func Init() {
	mu.Lock()
	defer mu.Unlock()
	if MessageMap == nil {
		MessageMap = make(map[string][]model.Message)
	}
}

// StreamCallback 流式响应回调函数，用于将实时内容传递给前端
// content: AI实时返回的内容片段
// done: 是否结束标识
type StreamCallback func(content string, done bool)

// TestAi 测试函数
func GetChat(rrole string,ccon string) {
	Init()
	role := rrole
	con :=  ccon
		// 测试时使用回调打印内容
	PostAI("1", role, con, func(content string, done bool) {
		fmt.Print(content)
		if done {
			fmt.Println("\n===== 流式响应结束 =====")
		}
	})
}

// PostAI 发送AI请求并处理流式响应
// id: 对话ID（用于区分不同对话）
// role: 角色（user/assistant等）
// con: 内容
// callback: 流式回调，实时返回内容给调用者（如前端）
func PostAI(id string, role string, con string, callback StreamCallback) {
	// 1. 检查回调是否存在（避免空指针）
	if callback == nil {
		fmt.Println("回调函数不能为空")
		return
	}

	// 2. 获取配置
	url := Cfg.Url
	key := Cfg.Key
	if url == "" || key == "" {
		callback("", true) // 通知前端结束
		fmt.Println("配置错误：URL或Key为空")
		return
	}

	// 3. 构建消息列表（包含历史对话）
	messages := SetMessages(id, role, con)

	// 4. 构建AI请求体
	aiReq, err := SetAiRequest(messages)
	if err != nil {
		callback("", true)
		fmt.Printf("构建请求失败: %v\n", err)
		return
	}

	// 5. 发送HTTP请求
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(aiReq))
	if err != nil {
		callback("", true)
		fmt.Printf("创建请求失败: %v\n", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		callback("", true)
		fmt.Printf("发送请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	// 6. 检查响应状态
	if resp.StatusCode != http.StatusOK {
		callback("", true)
		fmt.Printf("请求失败，状态码: %d\n", resp.StatusCode)
		return
	}

	// 7. 处理流式响应（核心逻辑）
	reader := bufio.NewReader(resp.Body)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				// 正常结束
				callback("", true)
				break
			}
			// 读取错误，通知前端结束
			fmt.Printf("读取响应失败: %v\n", err)
			callback("", true)
			break
		}

		// 去除SSE格式前缀和空白字符
		line = strings.TrimPrefix(line, "data: ")
		line = strings.TrimSpace(line)

		// 检查结束标记
		if line == "[DONE]" {
			callback("", true)
			break
		}

		// 解析JSON响应
		var streamResp model.StreamResponse
		if err := json.Unmarshal([]byte(line), &streamResp); err != nil {
			// 忽略单条解析错误，继续处理下一行
			continue
		}

		// 提取内容并通过回调传递给前端
		for _, choice := range streamResp.Choices {
			if *choice.Delta.Content != "" {
				// 实时传递内容片段（注意：这里假设Content是string类型，不是指针）
				callback(*choice.Delta.Content, false)

				// 可选：将AI的回复存入对话历史（如果需要多轮对话）
				mu.Lock()
				MessageMap[id] = append(MessageMap[id], model.Message{
					Role:    "assistant", // AI的角色通常是assistant
					Content: *choice.Delta.Content,
				})
				mu.Unlock()
			}
		}
	}
}

// SetMessages 维护对话历史（添加用户消息）
func SetMessages(id string, role string, con string) []model.Message {
	mu.Lock()
	defer mu.Unlock()

	// 初始化当前对话的消息列表（如果不存在）
	if _, ok := MessageMap[id]; !ok {
		MessageMap[id] = make([]model.Message, 0)
	}

	// 添加新消息
	newMsg := model.Message{
		Role:    role,
		Content: con,
	}
	MessageMap[id] = append(MessageMap[id], newMsg)

	// 返回当前对话的完整消息列表
	return MessageMap[id]
}

// SetAiRequest 构建AI请求的JSON体
func SetAiRequest(messages []model.Message) ([]byte, error) {
	requestBody := model.ChatRequest{
		Messages: messages,
		Model:    Cfg.Model,
		Stream:   true,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		fmt.Printf("JSON序列化失败: %v\n", err)
		return nil, err
	}

	return jsonBody, nil
}
