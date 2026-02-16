package dto

import "time"

// InstallmentCreateReq 创建分期账单请求
type InstallmentCreateReq struct {
	LedgerID        uint64    `json:"ledger_id" validate:"required"`               // 账本ID
	InstallmentName string    `json:"installment_name" validate:"required,max=50"` // 分期名称
	TotalAmount     float64   `json:"total_amount" validate:"required,gt=0"`       // 分期总金额
	TotalPeriod     int       `json:"total_period" validate:"required,gt=0"`       // 总期数
	PeriodAmount    float64   `json:"period_amount" validate:"required,gt=0"`      // 每期金额
	StartTime       time.Time `json:"start_time" validate:"required"`              // 开始时间
	PayAccountID    uint64    `json:"pay_account_id" validate:"required"`          // 还款账户ID
}

// InstallmentQueryReq 分期账单查询请求
type InstallmentQueryReq struct {
	PageReq
	LedgerID uint64 `json:"ledger_id" form:"ledger_id"` // 账本ID
	Status   int8   `json:"status" form:"status"`       // 状态
}

// InstallmentRepayReq 分期还款请求
type InstallmentRepayReq struct {
	Amount float64 `json:"amount" validate:"required,gt=0"` // 还款金额
}

// InstallmentResp 分期账单响应
type InstallmentResp struct {
	ID              uint64    `json:"id"`               // 分期账单ID
	UserID          uint64    `json:"user_id"`          // 用户ID
	LedgerID        uint64    `json:"ledger_id"`        // 账本ID
	InstallmentName string    `json:"installment_name"` // 分期名称
	TotalAmount     float64   `json:"total_amount"`     // 分期总金额
	TotalPeriod     int       `json:"total_period"`     // 总期数
	CurrentPeriod   int       `json:"current_period"`   // 已还期数
	PeriodAmount    float64   `json:"period_amount"`    // 每期金额
	StartTime       time.Time `json:"start_time"`       // 开始时间
	PayAccountID    uint64    `json:"pay_account_id"`   // 还款账户ID
	Status          int8      `json:"status"`           // 状态
	CreateTime      time.Time `json:"create_time"`      // 创建时间
	UpdateTime      time.Time `json:"update_time"`      // 更新时间
}
