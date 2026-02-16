package model

import (
	"time"
)

// SysNotification 系统通知模型
type SysNotification struct {
	ID               uint64     `gorm:"primaryKey" json:"id"`
	UserID           uint64     `gorm:"index" json:"user_id"`
	Title            string     `gorm:"size:100;not null" json:"title"`
	Content          string     `gorm:"type:text;not null" json:"content"`
	NotificationType uint8      `gorm:"not null" json:"notification_type"` // 通知类型 1-系统通知 2-账单提醒 3-会员提醒
	IsRead           uint8      `gorm:"default:0" json:"is_read"`          // 是否已读 0-未读 1-已读
	ExpireTime       *time.Time `json:"expire_time"`                       // 过期时间
	Deleted          uint8      `gorm:"default:0" json:"deleted"`
	CreateTime       time.Time  `gorm:"autoCreateTime" json:"create_time"`
}

// TableName 指定表名
func (SysNotification) TableName() string {
	return "sys_notification"
}

// BeforeCreate 创建前钩子
func (s *SysNotification) BeforeCreate() error {
	s.CreateTime = time.Now()
	return nil
}
