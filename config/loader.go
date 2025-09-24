package config

import (
	"log"

	"AiChat.com/model"
	"github.com/spf13/viper"
)

// 加载配置文件并返回Config结构体
func LoadConfig(path string)(*model.AiStruct,error)  {
	// 设置viper
	viper.SetConfigFile(path)  // 配置文件路径
	viper.SetConfigType("yaml") // 明确配置类型

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	// 解析到结构体
	var ai model.AiStruct
	if err:=viper.Unmarshal(&ai);err!=nil{
		return nil,err
	}
	return &ai,nil
}

// 初始化配置（项目中直接调用此方法获取配置）
func InitConfig() *model.AiStruct {
	cfg, err := LoadConfig("./config/AI.yaml") // 指向你的yaml文件路径
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	return cfg
}