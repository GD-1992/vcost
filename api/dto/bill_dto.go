package dto

import "time"

// BillCreateReq 创建账单请求
type BillCreateReq struct {
	LedgerID        uint64    `json:"ledger_id" validate:"required"`                       // 账本ID
	BillType        int8      `json:"bill_type" validate:"required,oneof=1 2 3 4 5 6 7 8"` // 账单类型
	CategoryID      uint64    `json:"category_id" validate:"required"`                     // 分类ID
	AccountID       uint64    `json:"account_id" validate:"required"`                      // 账户ID
	TargetAccountID *uint64   `json:"target_account_id"`                                   // 目标账户ID（转账用）
	Amount          float64   `json:"amount" validate:"required,gt=0"`                     // 金额
	Currency        string    `json:"currency" validate:"required"`                        // 币种
	BillTime        time.Time `json:"bill_time" validate:"required"`                       // 记账时间
	Remark          string    `json:"remark" validate:"omitempty,max=500"`                 // 备注
	BillImg         string    `json:"bill_img" validate:"omitempty,max=255"`               // 账单图片
	TagIDs          []uint64  `json:"tag_ids"`                                             // 标签ID列表
}

// BillQueryReq 账单查询请求
type BillQueryReq struct {
	PageReq
	LedgerID   uint64 `json:"ledger_id" form:"ledger_id"`     // 账本ID
	BillType   int8   `json:"bill_type" form:"bill_type"`     // 账单类型
	CategoryID uint64 `json:"category_id" form:"category_id"` // 分类ID
	AccountID  uint64 `json:"account_id" form:"account_id"`   // 账户ID
	StartTime  string `json:"start_time" form:"start_time"`   // 开始时间
	EndTime    string `json:"end_time" form:"end_time"`       // 结束时间
}

// BillResp 账单响应
type BillResp struct {
	ID                uint64    `json:"id"`
	UserID            uint64    `json:"user_id"`
	LedgerID          uint64    `json:"ledger_id"`
	BillType          int8      `json:"bill_type"`
	CategoryID        uint64    `json:"category_id"`
	CategoryName      string    `json:"category_name"` // 分类名称（关联查询）
	AccountID         uint64    `json:"account_id"`
	AccountName       string    `json:"account_name"` // 账户名称（关联查询）
	TargetAccountID   *uint64   `json:"target_account_id"`
	TargetAccountName string    `json:"target_account_name"` // 目标账户名称
	Amount            float64   `json:"amount"`
	Currency          string    `json:"currency"`
	BillTime          time.Time `json:"bill_time"`
	Remark            string    `json:"remark"`
	BillImg           string    `json:"bill_img"`
	Tags              []string  `json:"tags"` // 标签名称列表
	CreateTime        time.Time `json:"create_time"`
	UpdateTime        time.Time `json:"update_time"`
}

// BillUpdateReq 更新账单请求
type BillUpdateReq struct {
	CategoryID      *uint64 `json:"category_id"`       // 分类ID
	Amount          float64 `json:"amount"`            // 金额
	BillTime        string  `json:"bill_time"`         // 记账时间
	TargetAccountID *uint64 `json:"target_account_id"` // 目标账户ID
	Remark          string  `json:"remark"`            // 备注
	BillImg         string  `json:"bill_img"`          // 账单图片
}
