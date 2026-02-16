package dto

import "time"

// LedgerCreateReq 创建账本请求
type LedgerCreateReq struct {
	LedgerName    string                 `json:"ledger_name" validate:"required,max=50"`           // 账本名称
	Description   string                 `json:"description" validate:"omitempty,max=255"`         // 描述
	Currency      string                 `json:"currency" validate:"required,max=10"`              // 币种
	MonthStartDay int8                   `json:"month_start_day" validate:"required,min=1,max=28"` // 月度起始日
	IsDefault     int8                   `json:"is_default" validate:"oneof=0 1"`                  // 是否默认账本
	ExtJSON       map[string]interface{} `json:"ext_json"`                                         // 扩展配置
}

// LedgerUpdateReq 更新账本请求（复用创建字段，ID必传）
type LedgerUpdateReq struct {
	ID            uint64                 `json:"id" validate:"required"`                            // 账本ID
	LedgerName    string                 `json:"ledger_name" validate:"omitempty,max=50"`           // 账本名称
	Description   string                 `json:"description" validate:"omitempty,max=255"`          // 描述
	Currency      string                 `json:"currency" validate:"omitempty,max=10"`              // 币种
	MonthStartDay int8                   `json:"month_start_day" validate:"omitempty,min=1,max=28"` // 月度起始日
	IsDefault     int8                   `json:"is_default" validate:"omitempty,oneof=0 1"`         // 是否默认账本
	ExtJSON       map[string]interface{} `json:"ext_json"`                                          // 扩展配置
}

// LedgerShareReq 共享账本请求
type LedgerShareReq struct {
	LedgerID   uint64     `json:"ledger_id" validate:"required"`              // 账本ID
	UserID     uint64     `json:"user_id" validate:"required"`                // 被共享用户ID
	Permission int8       `json:"permission" validate:"required,oneof=1 2 3"` // 权限
	ExpireTime *time.Time `json:"expire_time"`                                // 过期时间
}

// LedgerResp 账本响应
type LedgerResp struct {
	ID            uint64                 `json:"id"`
	LedgerName    string                 `json:"ledger_name"`
	OwnerID       uint64                 `json:"owner_id"`
	Description   string                 `json:"description"`
	Currency      string                 `json:"currency"`
	MonthStartDay int8                   `json:"month_start_day"`
	IsDefault     int8                   `json:"is_default"`
	ExtJSON       map[string]interface{} `json:"ext_json"`
	CreateTime    time.Time              `json:"create_time"`
	UpdateTime    time.Time              `json:"update_time"`
}
