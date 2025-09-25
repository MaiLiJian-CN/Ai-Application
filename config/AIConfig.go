package config

// AiStruct 配置结构体（保持不变）
type AIConfig struct {
	Url   string `mapstructure:"url"`   // AI接口地址
	Key   string `mapstructure:"key"`   // AI接口密钥
	Model string `mapstructure:"model"` // 默认模型名

	// 新增：MySQL配置项（与YAML中的mysql节点对应）
	MySQL struct {
		User     string `mapstructure:"user"`     // 数据库用户名
		Password string `mapstructure:"password"` // 数据库密码
		Addr     string `mapstructure:"addr"`     // 地址，如 "localhost:3306"
		DBName   string `mapstructure:"dbname"`   // 数据库名
	} `mapstructure:"mysql"` // 对应YAML中的mysql节点

	RedisConfig struct {
		Addr     string `mapstructure:"addr"`     // 如 "localhost:6379"
		Password string `mapstructure:"password"` // 无密码则为空
		DB       int    `mapstructure:"db"`       // 数据库编号，默认0
	}
}
