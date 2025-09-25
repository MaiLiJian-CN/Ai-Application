package router

import (

	"AiChat.com/controller"
	"github.com/gin-gonic/gin"
)

// SetupRouter 初始化路由并返回 Gin 引擎
func SetupRouter() *gin.Engine {
	// 创建路由器
	r := gin.Default()

	// 基础路由
	r.POST("/register", controller.UserRegister)

	// 用户相关路由
	// setupUserRoutes(r)
	r.POST("/chat",controller.UserSendAI)
	// API 分组路由
	// setupAPIRoutes(r)

	r.GET("/getHistory",controller.GetHistory)
	return r
}
