package dto

// TagCreateReq 创建标签请求
type TagCreateReq struct {
	Name     string  `json:"name" validate:"required,max=50"`  // 标签名称
	Color    string  `json:"color" validate:"required,max=20"` // 标签颜色
	LedgerID *uint64 `json:"ledger_id"`                        // 账本ID（可选，为空时为全局标签）
}

// TagUpdateReq 更新标签请求
type TagUpdateReq struct {
	Name  string `json:"name" validate:"omitempty,max=50"`  // 标签名称
	Color string `json:"color" validate:"omitempty,max=20"` // 标签颜色
}

// TagResp 标签响应
type TagResp struct {
	ID         uint64  `json:"id"`          // 标签ID
	UserID     uint64  `json:"user_id"`     // 用户ID
	LedgerID   *uint64 `json:"ledger_id"`   // 账本ID（为空时为全局标签）
	Name       string  `json:"name"`        // 标签名称
	Color      string  `json:"color"`       // 标签颜色
	UseCount   int     `json:"use_count"`   // 使用次数
	CreateTime int64   `json:"create_time"` // 创建时间
	UpdateTime int64   `json:"update_time"` // 更新时间
}
