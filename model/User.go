package model
// 定义数据库模型
type User struct {
    ID   string `gorm:"type:char(36);primary_key"` // UUID长度固定为36位
    Name string `gorm:"type:varchar(50);unique;not null" json:"name"` // 唯一且非空
}