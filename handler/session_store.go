package handler

import (
	"fmt"
	"time"

	"AiChat.com/config"
	
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var db *gorm.DB

// Session 会话模型（对应数据库表）
type Session struct {
	ID        string    `gorm:"primaryKey;type:varchar(64)"` // 会话ID（map的key）
	CreatedAt time.Time // 创建时间（GORM自动维护）
}

// 初始化GORM连接（替代原生SQL的InitDB）
func InitDB() error {
	var err error
	cfg := config.InitConfig() // 从配置获取MySQL信息

	// 构建MySQL连接DSN（GORM兼容格式）
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.MySQL.User,
		cfg.MySQL.Password,
		cfg.MySQL.Addr,
		cfg.MySQL.DBName,
	)

	// 连接数据库
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("GORM连接数据库失败: %v", err)
	}

	// 自动迁移表结构（不存在则创建，存在则忽略）
	return db.AutoMigrate(&Session{})
}

// IsSessionExist 检查会话是否存在（GORM版本）
func IsSessionExist(sessionID string) (bool, error) {
	var count int64
	result := db.Model(&Session{}).Where("id = ?", sessionID).Count(&count)
	if result.Error != nil {
		return false, fmt.Errorf("查询会话失败: %v", result.Error)
	}
	return count > 0, nil
}

// CreateSession 创建会话（GORM版本，自动忽略重复ID）
func CreateSession(sessionID string) error {
	// 使用FirstOrCreate：存在则查询，不存在则创建
	result := db.FirstOrCreate(&Session{}, Session{ID: sessionID})
	if result.Error != nil {
		return fmt.Errorf("创建会话失败: %v", result.Error)
	}
	return nil
}

// CleanExpiredSessions 清理过期会话（GORM版本）
func CleanExpiredSessions(expireDays int) error {
	// 删除N天前的会话
	result := db.Where("created_at < ?", time.Now().AddDate(0, 0, -expireDays)).Delete(&Session{})
	if result.Error != nil {
		return fmt.Errorf("清理过期会话失败: %v", result.Error)
	}
	return nil
}
