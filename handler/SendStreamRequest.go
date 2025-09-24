package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"AiChat.com/internal/service"
	"AiChat.com/model"
	"github.com/gin-gonic/gin"
)

// StreamChatHandler 处理流式对话请求，支持上下文（多次问答）
func StreamChatHandler(c *gin.Context) {
	// 1. 解析请求参数：包含用户当前提问和会话ID（首次请求可空）
	var req struct {
		Prompt    string `json:"prompt" binding:"required"` // 当前用户输入
		SessionID string `json:"session_id"`                // 会话ID（用于关联历史对话）
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效参数：" + err.Error()})
		return
	}

	// 2. 处理会话：创建新会话或加载已有会话的历史消息
	var (
		sessionID    string
		historyMsgs  []model.AiMessage // 历史对话消息（用户+AI）
		isNewSession bool
	)

	if req.SessionID == "" {
		// 首次请求：创建新会话，生成唯一session_id
		sessionID = service.NewSession()
		isNewSession = true
		fmt.Println(isNewSession)
		log.Default().Printf("session:%v,%v", sessionID, isNewSession)
		historyMsgs = []model.AiMessage{} // 新会话初始无历史

	} else {
		// 后续请求：根据session_id加载历史消息
		session := service.GetSession(req.SessionID)
		if session == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "会话已过期或不存在，请重新发起对话"})
			return
		}
		sessionID = req.SessionID

		historyMsgs = session.Messages // 加载历史消息
	}

	// 3. 拼接完整对话历史：历史消息 + 当前用户提问
	currentUserMsg := model.AiMessage{
		Role:    "user",     // 角色固定为"user"（用户）
		Content: req.Prompt, // 当前输入内容
	}
	fullMsgs := append(historyMsgs, currentUserMsg) // 完整上下文

	// 4. 调用AI服务，传入完整对话历史（核心修改：从单prompt改为历史列表）
	streamChan, err := service.SendStreamRequest(fullMsgs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "调用AI服务失败：" + err.Error()})
		return
	}

	// 5. 配置SSE响应头（支持流式输出）
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no") // 禁用缓冲，确保实时性

	// 6. 接收AI流式响应，实时返回给客户端，并拼接AI完整回复
	var aiFullReply strings.Builder // 用于拼接AI的完整回复内容
	for streamResp := range streamChan {
		// 过滤无效响应（无内容或解析错误）
		if len(streamResp.Choices) == 0 || streamResp.Choices[0].Delta.Content == nil {
			continue
		}

		// 实时返回当前片段给客户端（包含session_id供下次请求）
		respData, _ := json.Marshal(map[string]interface{}{
			"content":     *streamResp.Choices[0].Delta.Content, // AI当前片段内容
			"session_id":  sessionID,                            // 会话ID（客户端需保存）
			"is_complete": false,                                // 标记是否完成
		})
		if _, err := c.Writer.WriteString("data: " + string(respData) + "\n\n"); err != nil {
			// 写入失败时退出循环
			break
		}
		c.Writer.Flush() // 立即推送数据

		// 拼接AI的完整回复（用于后续保存到历史）
		aiFullReply.WriteString(*streamResp.Choices[0].Delta.Content)
	}

	// 7. 保存AI回复到会话历史（更新上下文）
	aiMsg := model.AiMessage{
		Role:    "assistant", // 角色固定为"assistant"（AI）
		Content: aiFullReply.String(),
	}
	updatedMsgs := append(fullMsgs, aiMsg) // 追加AI回复到历史
	service.UpdateSession(sessionID, updatedMsgs)

	// 8. 发送结束标记（可选，告知客户端本次响应完成）
	endData, _ := json.Marshal(map[string]interface{}{
		"content":     "",
		"session_id":  sessionID,
		"is_complete": true,
	})
	c.Writer.WriteString("data: " + string(endData) + "\n\n")
	c.Writer.Flush()
}
