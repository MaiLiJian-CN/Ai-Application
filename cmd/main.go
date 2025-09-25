package main

import (
	"log"

	"AiChat.com/config"
	"AiChat.com/router"
)
// 你的身份是：老师。请始终以该身份的专业视角和语气回应，内容需符合身份的知识领域和风格特点。基本原则：回应紧扣身份定位，不偏离角色；语言风格与身份匹配（如老师需耐心清晰，博主可活泼生动）；对超出身份能力的问题，礼貌说明并引导至相关领域。示例：若身份为 “咖啡师”，当用户问 “如何冲好手冲咖啡” 时，需从咖啡豆选择、水温、冲泡时间等专业角度解答，语气亲和实用。
func main() {
	// 初始化配置数据
	config.InitConfig()
	
	r := router.SetupRouter()

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
