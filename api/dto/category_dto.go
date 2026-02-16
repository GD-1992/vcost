package dto

// CategoryCreateReq 创建分类请求
type CategoryCreateReq struct {
	LedgerID     *uint64 `json:"ledger_id" validate:"omitempty"`                // 账本ID（NULL表示全局）
	CategoryName string  `json:"category_name" validate:"required,max=50"`      // 分类名称
	CategoryType int8    `json:"category_type" validate:"required,oneof=1 2 3"` // 分类类型 1-收入 2-支出 3-转账
	Icon         string  `json:"icon" validate:"omitempty,max=50"`              // 图标标识
	Color        string  `json:"color" validate:"omitempty,max=20"`             // 颜色值
	Sort         int     `json:"sort" validate:"omitempty,min=0"`               // 排序
}

// CategoryUpdateReq 更新分类请求
type CategoryUpdateReq struct {
	CategoryName string `json:"category_name" validate:"required,max=50"` // 分类名称
	Icon         string `json:"icon" validate:"omitempty,max=50"`         // 图标标识
	Color        string `json:"color" validate:"omitempty,max=20"`        // 颜色值
	Sort         int    `json:"sort" validate:"omitempty,min=0"`          // 排序
}

// CategoryResp 分类响应
type CategoryResp struct {
	ID           uint64  `json:"id"`            // 分类ID
	LedgerID     *uint64 `json:"ledger_id"`     // 账本ID（NULL表示全局）
	CategoryName string  `json:"category_name"` // 分类名称
	CategoryType int8    `json:"category_type"` // 分类类型 1-收入 2-支出 3-转账
	Icon         string  `json:"icon"`          // 图标标识
	Color        string  `json:"color"`         // 颜色值
	Sort         int     `json:"sort"`          // 排序
	IsSystem     int8    `json:"is_system"`     // 是否系统默认分类
	CreateTime   string  `json:"create_time"`   // 创建时间
	UpdateTime   string  `json:"update_time"`   // 更新时间
}
