package controller

import (
	"fmt"

	"AiChat.com/handler"
	"github.com/gin-gonic/gin"
)


func GetHistory(ctx *gin.Context) {
	// 从请求参数中获取对话ID（可根据实际情况从path/query/form中获取）
	id := ctx.Query("id")
	if id == "" {
		ctx.JSON(400, gin.H{"error": "对话ID不能为空"})
		return
	}

	// // 1. 构造Redis中的键（与存储时保持一致）
	// key := fmt.Sprintf("chat:history:%s", id)

	// // 2. 调用Redis的DEL命令删除键（会同时删除整个列表）
	// // DEL命令返回被删除的键数量（1表示成功删除，0表示键不存在）
	// config.Rdb.Del(config.Ctx, key).Result()

	// 调用获取历史记录的函数
	history, err := handler.GetChatHistory(id)
	if err != nil {
		ctx.JSON(500, gin.H{"error": fmt.Sprintf("获取历史记录失败: %v", err)})
		return
	}

	// 返回历史记录
	ctx.JSON(200, gin.H{
		"chat_id": id,
		"count":   len(history),
		"history": history,
	})
}