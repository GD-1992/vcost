package dto

import "time"

// CycleBillCreateReq 创建周期账单请求
type CycleBillCreateReq struct {
	LedgerID        uint64     `json:"ledger_id" validate:"required"`                       // 账本ID
	BillType        int8       `json:"bill_type" validate:"required,oneof=1 2 3 4 5 6 7 8"` // 账单类型
	CategoryID      uint64     `json:"category_id" validate:"required"`                     // 分类ID
	AccountID       uint64     `json:"account_id" validate:"required"`                      // 账户ID
	TargetAccountID *uint64    `json:"target_account_id"`                                   // 目标账户ID（转账用）
	Amount          float64    `json:"amount" validate:"required,gt=0"`                     // 金额
	Currency        string     `json:"currency" validate:"required"`                        // 币种
	CycleType       int8       `json:"cycle_type" validate:"required,oneof=1 2 3 4 5"`      // 周期类型
	CycleInterval   int        `json:"cycle_interval" validate:"required,gt=0"`             // 周期间隔
	StartTime       time.Time  `json:"start_time" validate:"required"`                      // 开始时间
	EndTime         *time.Time `json:"end_time"`                                            // 结束时间
	ExecuteDay      string     `json:"execute_day" validate:"omitempty,max=50"`             // 执行日
	Remark          string     `json:"remark" validate:"omitempty,max=500"`                 // 备注
}

// CycleBillQueryReq 周期账单查询请求
type CycleBillQueryReq struct {
	PageReq
	LedgerID uint64 `json:"ledger_id" form:"ledger_id"` // 账本ID
	Status   int8   `json:"status" form:"status"`       // 状态
}

// CycleBillUpdateReq 更新周期账单请求
type CycleBillUpdateReq struct {
	Status int8   `json:"status" validate:"required,oneof=0 1"` // 状态（0-暂停，1-运行中）
	Remark string `json:"remark" validate:"omitempty,max=500"`  // 备注
}

// CycleBillResp 周期账单响应
type CycleBillResp struct {
	ID              uint64     `json:"id"`                // 周期账单ID
	UserID          uint64     `json:"user_id"`           // 用户ID
	LedgerID        uint64     `json:"ledger_id"`         // 账本ID
	BillType        int8       `json:"bill_type"`         // 账单类型
	CategoryID      uint64     `json:"category_id"`       // 分类ID
	AccountID       uint64     `json:"account_id"`        // 账户ID
	TargetAccountID *uint64    `json:"target_account_id"` // 目标账户ID
	Amount          float64    `json:"amount"`            // 金额
	Currency        string     `json:"currency"`          // 币种
	CycleType       int8       `json:"cycle_type"`        // 周期类型
	CycleInterval   int        `json:"cycle_interval"`    // 周期间隔
	StartTime       time.Time  `json:"start_time"`        // 开始时间
	EndTime         *time.Time `json:"end_time"`          // 结束时间
	ExecuteDay      string     `json:"execute_day"`       // 执行日
	Status          int8       `json:"status"`            // 状态
	Remark          string     `json:"remark"`            // 备注
	CreateTime      time.Time  `json:"create_time"`       // 创建时间
	UpdateTime      time.Time  `json:"update_time"`       // 更新时间
}
