package config

import (
	"context"
	"fmt"
	"log"
	"time"

	"AiChat.com/model"
	"github.com/go-redis/redis/v8"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	Cfg *AIConfig
	DB  *gorm.DB
	Rdb *redis.Client
	Ctx = context.Background() // Redis操作需要的上下文
)

// 加载配置文件并返回Config结构体
func LoadConfig(path string) (*AIConfig, error) {
	// 设置viper
	viper.SetConfigFile(path)   // 配置文件路径
	viper.SetConfigType("yaml") // 明确配置类型

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	// 解析到结构体
	var ai AIConfig
	if err := viper.Unmarshal(&ai); err != nil {
		return nil, err
	}
	return &ai, nil
}

// 初始化配置（项目中直接调用此方法获取配置）
func InitConfig() {
	cfg, err := LoadConfig("./config/AI.yaml") // 指向你的yaml文件路径
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	Cfg = cfg
	err = InitMysql()
	if err != nil {
		log.Fatalf("InitMysql()报错:%v", err)
	}
	InitRedis()
}

func InitMysql() error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		Cfg.MySQL.User,
		Cfg.MySQL.Password,
		Cfg.MySQL.Addr,
		Cfg.MySQL.DBName,
	)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 日志模式
	})
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return err
	}
	DB = db
	fmt.Println("数据库连接成功")
	err = DB.AutoMigrate(&model.User{})
	if err != nil {
		panic("自动迁移失败: " + err.Error())
		return err
	}
	return nil
}


// 初始化函数：连接Redis，替代原有的map初始化
func InitRedis() error {
	// 从配置获取Redis连接信息
	redisCfg := Cfg.RedisConfig
	Rdb = redis.NewClient(&redis.Options{
		Addr:     redisCfg.Addr,
		Password: redisCfg.Password,
		DB:       redisCfg.DB,
		// 可选：设置超时
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		PoolSize:     10, // 连接池大小
	})

	// 测试连接
	_, err := Rdb.Ping(Ctx).Result()
	if err != nil {
		return fmt.Errorf("Redis连接失败: %v", err)
	}
	fmt.Println("Redis连接成功")
	return nil
}
