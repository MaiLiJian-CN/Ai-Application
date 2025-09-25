package controller

import (
	"fmt"
	"log"
	"net/http"

	"AiChat.com/config"
	"AiChat.com/handler"
	"AiChat.com/model"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func UserRegister(ctx *gin.Context) {
	//用户注册，生成一个id
	id := uuid.New().String()
	//获取用户名
	name := ctx.GetHeader("username")
	user := model.User{
		ID:   id,
		Name: name,
	}
	tx := config.DB.Create(&user)
	if tx.Error != nil {
		log.Default().Printf("插入失败:%v", tx.Error)
		ctx.JSON(400, gin.H{
			"msg": fmt.Sprintf("插入失败:%v", tx.Error),
		})
		return
	}
	ctx.JSON(200, gin.H{
		"msg": fmt.Sprintf("生成的uuid:%v", user.ID),
	})
}



func UserSendAI(ctx *gin.Context) {
	var req model.ReqBody
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "请求参数错误",
			"detail": err.Error(),
		})
		return
	}

	// 设置SSE响应头，支持流式推送
	ctx.Header("Content-Type", "text/event-stream")
	ctx.Header("Cache-Control", "no-cache")
	ctx.Header("Connection", "keep-alive")
	ctx.Header("Access-Control-Allow-Origin", "*") // 跨域支持（生产环境按需调整）

	// 回调函数：同时输出到终端和前端
	callback := func(content string, done bool) {
		// 输出到终端
		fmt.Print(content)

		// 推送到前端（仅发送文本内容）
		if content != "" {
			// 用SSE格式推送纯文本（不包含任何额外结构）
			if _, err := fmt.Fprintf(ctx.Writer, "data: %s\n\n", content); err != nil {
				log.Printf("推送失败: %v", err)
			}
			ctx.Writer.Flush() // 立即刷新
		}

		// 结束标识
		if done {
			fmt.Println("\n===== 流式响应结束 =====")
			_, _ = fmt.Fprintf(ctx.Writer, "data: [DONE]\n\n")
			ctx.Writer.Flush()
		}
	}

	// 监听客户端断开
	go func() {
		<-ctx.Request.Context().Done()
		log.Println("客户端已断开连接")
	}()

	// 调用AI处理
	handler.PostAI(req.Uuid, req.RoleName, req.Conn, callback)
}