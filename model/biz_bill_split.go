package model

import (
	"time"
)

// BizBillSplit 账单拆分模型
type BizBillSplit struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	BillID     uint64    `gorm:"index" json:"bill_id"`
	CategoryID uint64    `gorm:"index" json:"category_id"`
	Amount     float64   `gorm:"type:decimal(16,2);not null" json:"amount"`
	Percentage float64   `gorm:"type:decimal(5,2);not null" json:"percentage"`
	Remark     string    `gorm:"size:255" json:"remark"`
	CreateTime time.Time `gorm:"autoCreateTime" json:"create_time"`
}

// TableName 指定表名
func (BizBillSplit) TableName() string {
	return "biz_bill_split"
}

// BeforeCreate 创建前钩子
func (b *BizBillSplit) BeforeCreate() error {
	b.CreateTime = time.Now()
	return nil
}
