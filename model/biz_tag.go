package model

import (
	"time"
)

// BizTag 标签模型
type BizTag struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	UserID     uint64    `gorm:"index" json:"user_id"`
	LedgerID   *uint64   `gorm:"index" json:"ledger_id"`
	TagName    string    `gorm:"size:30;not null" json:"tag_name"`
	Color      string    `gorm:"size:20;default:'#999999'" json:"color"`
	Deleted    uint8     `gorm:"default:0" json:"deleted"`
	CreateTime time.Time `gorm:"autoCreateTime" json:"create_time"`
	UpdateTime time.Time `gorm:"autoUpdateTime" json:"update_time"`
}

// TableName 指定表名
func (BizTag) TableName() string {
	return "biz_tag"
}

// BeforeCreate 创建前钩子
func (b *BizTag) BeforeCreate() error {
	b.CreateTime = time.Now()
	b.UpdateTime = time.Now()
	return nil
}

// BeforeUpdate 更新前钩子
func (b *BizTag) BeforeUpdate() error {
	b.UpdateTime = time.Now()
	return nil
}
