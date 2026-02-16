package model

import (
	"time"
)

// SysLog 系统日志模型
type SysLog struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	UserID     *uint64   `gorm:"index" json:"user_id"`                 // 用户ID（NULL表示系统操作）
	Module     string    `gorm:"size:50;not null;index" json:"module"` // 操作模块
	Action     string    `gorm:"size:100;not null" json:"action"`      // 操作动作
	RequestIP  string    `gorm:"size:50" json:"request_ip"`            // 请求IP
	UserAgent  string    `gorm:"size:255" json:"user_agent"`           // 用户代理
	Params     string    `gorm:"type:text" json:"params"`              // 操作参数
	Result     string    `gorm:"type:text" json:"result"`              // 操作结果
	Status     uint8     `gorm:"default:1" json:"status"`              // 操作状态 0-失败 1-成功
	ErrorMsg   string    `gorm:"type:text" json:"error_msg"`           // 错误信息
	CreateTime time.Time `gorm:"autoCreateTime;index" json:"create_time"`
}

// TableName 指定表名
func (SysLog) TableName() string {
	return "sys_log"
}

// BeforeCreate 创建前钩子
func (s *SysLog) BeforeCreate() error {
	s.CreateTime = time.Now()
	return nil
}
