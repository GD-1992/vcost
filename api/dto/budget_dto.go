package dto

// BudgetCreateReq 创建预算请求
type BudgetCreateReq struct {
	LedgerID     uint64  `json:"ledger_id" validate:"required"`             // 账本ID
	BudgetType   int8    `json:"budget_type" validate:"required,oneof=1 2"` // 预算类型
	CategoryID   *uint64 `json:"category_id"`                               // 分类ID（仅分类预算有效）
	CycleType    int8    `json:"cycle_type" validate:"required,oneof=1 2"`  // 周期类型
	BudgetAmount float64 `json:"budget_amount" validate:"required,gt=0"`    // 预算金额
	Year         int     `json:"year" validate:"required,gt=0"`             // 年份
	Month        *int8   `json:"month" validate:"omitempty,min=1,max=12"`   // 月份（仅月度预算有效）
}

// BudgetQueryReq 预算查询请求
type BudgetQueryReq struct {
	PageReq
	LedgerID   uint64 `json:"ledger_id" form:"ledger_id"`     // 账本ID
	BudgetType int8   `json:"budget_type" form:"budget_type"` // 预算类型
	CycleType  int8   `json:"cycle_type" form:"cycle_type"`   // 周期类型
	Year       int    `json:"year" form:"year"`               // 年份
	Month      int8   `json:"month" form:"month"`             // 月份
}

// BudgetUpdateReq 更新预算请求
type BudgetUpdateReq struct {
	BudgetAmount float64 `json:"budget_amount" validate:"required,gt=0"` // 预算金额
}

// BudgetResp 预算响应
type BudgetResp struct {
	ID           uint64  `json:"id"`            // 预算ID
	UserID       uint64  `json:"user_id"`       // 用户ID
	LedgerID     uint64  `json:"ledger_id"`     // 账本ID
	BudgetType   int8    `json:"budget_type"`   // 预算类型
	CategoryID   *uint64 `json:"category_id"`   // 分类ID
	CycleType    int8    `json:"cycle_type"`    // 周期类型
	BudgetAmount float64 `json:"budget_amount"` // 预算金额
	Year         int     `json:"year"`          // 年份
	Month        *int8   `json:"month"`         // 月份
	UsedAmount   float64 `json:"used_amount"`   // 已使用金额
	RemainAmount float64 `json:"remain_amount"` // 剩余金额
}
