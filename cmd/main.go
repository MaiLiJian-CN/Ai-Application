package main

import (
	"fmt"

	"AiChat.com/handler"
)


func main(){
	// 初始化MySQL数据库（必须在使用会话功能前调用）
	if err := handler.InitDB(); err != nil {
		panic(fmt.Sprintf("初始化MySQL失败: %v", err))
	}
	// 初始化内存map
	handler.Init()
}
// func main() {
// 	r := gin.Default()

// 	// 配置跨域（关键步骤）
// 	r.Use(cors.New(cors.Config{
// 		AllowOrigins:     []string{"http://localhost:8085","http://127.0.0.1:8085"}, // 允许前端域名（开发环境）
// 		AllowMethods:     []string{"GET", "POST", "OPTIONS"}, // 允许的请求方法
// 		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"}, // 允许的请求头
// 		ExposeHeaders:    []string{"Content-Length"},
// 		AllowCredentials: true,
// 		MaxAge:           12 * time.Hour, // 预检请求的缓存时间
// 	}))


// 	r.Static("/static", "./static")

// 	r.GET("/", func(c *gin.Context) {
// 		c.File("./static/index.html")
// 	})

// 	// 新增流式聊天接口
// 	// r.POST("/ai/stream-chat", handler.StreamChatHandler)

// 	if err := r.Run(":8085"); err != nil {
// 		log.Fatalf("启动服务失败: %v", err)
// 	}
// }
