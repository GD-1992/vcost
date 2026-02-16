package model

// BizCategory 收支分类表
type BizCategory struct {
	BaseModel
	UserID       uint64  `gorm:"column:user_id;type:bigint;not null;uniqueIndex:uk_user_ledger_name;index:idx_user_type;comment:用户ID" json:"user_id"`
	LedgerID     *uint64 `gorm:"column:ledger_id;type:bigint;uniqueIndex:uk_user_ledger_name;comment:账本ID（NULL表示全局）" json:"ledger_id"`
	CategoryName string  `gorm:"column:category_name;type:varchar(50);not null;uniqueIndex:uk_user_ledger_name;comment:分类名称" json:"category_name"`
	CategoryType int8    `gorm:"column:category_type;type:tinyint;not null;uniqueIndex:uk_user_ledger_name;index:idx_user_type;comment:分类类型 1-收入 2-支出 3-转账" json:"category_type"`
	Icon         string  `gorm:"column:icon;type:varchar(50);comment:图标标识" json:"icon"`
	Color        string  `gorm:"column:color;type:varchar(20);default:'#666666';comment:颜色值" json:"color"`
	Sort         int     `gorm:"column:sort;type:int;not null;default:0;comment:排序" json:"sort"`
	IsSystem     int8    `gorm:"column:is_system;type:tinyint;not null;default:0;comment:是否系统默认分类" json:"is_system"`
}

func (BizCategory) TableName() string {
	return "biz_category"
}
