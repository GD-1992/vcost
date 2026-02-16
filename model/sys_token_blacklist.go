package model

import (
	"time"
)

// SysTokenBlacklist Token黑名单模型
type SysTokenBlacklist struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Token     string    `gorm:"type:text;not null;uniqueIndex" json:"token"` // Token字符串
	TokenID   string    `gorm:"type:varchar(100);index" json:"token_id"`     // JWT的jti
	UserID    uint64    `gorm:"index" json:"user_id"`                        // 用户ID
	ExpiresAt time.Time `gorm:"index" json:"expires_at"`                     // Token过期时间
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`            // 创建时间
}

// TableName 指定表名
func (SysTokenBlacklist) TableName() string {
	return "sys_token_blacklist"
}
