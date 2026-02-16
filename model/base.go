package model

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel 基础模型字段，适配自定义软删除/时间字段
type BaseModel struct {
	ID         uint64         `gorm:"primarykey;autoIncrement" json:"id"`
	Deleted    int8           `gorm:"column:deleted;type:tinyint;default:0;comment:软删除 0-未删 1-已删" json:"-"`
	CreateTime time.Time      `gorm:"column:create_time;type:datetime;default:CURRENT_TIMESTAMP;comment:创建时间" json:"create_time"`
	UpdateTime time.Time      `gorm:"column:update_time;type:datetime;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;comment:更新时间" json:"update_time"`
	DeletedAt  gorm.DeletedAt `gorm:"-" json:"-"` // 禁用gorm默认软删除
}

// BeforeDelete 自定义软删除逻辑
func (bm *BaseModel) BeforeDelete(tx *gorm.DB) error {
	bm.Deleted = 1
	bm.UpdateTime = time.Now()
	return tx.Model(bm).UpdateColumns(map[string]interface{}{
		"deleted":     bm.Deleted,
		"update_time": bm.UpdateTime,
	}).Error
}
