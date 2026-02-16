package model

// BizBudget 预算表
type BizBudget struct {
	BaseModel
	UserID       uint64  `gorm:"column:user_id;type:bigint;not null;uniqueIndex:uk_user_ledger_type;index:idx_user_year;comment:用户ID" json:"user_id"`
	LedgerID     uint64  `gorm:"column:ledger_id;type:bigint;not null;uniqueIndex:uk_user_ledger_type;comment:账本ID" json:"ledger_id"`
	BudgetType   int8    `gorm:"column:budget_type;type:tinyint;not null;uniqueIndex:uk_user_ledger_type;comment:预算类型 1-总预算 2-分类预算" json:"budget_type"`
	CategoryID   *uint64 `gorm:"column:category_id;type:bigint;uniqueIndex:uk_user_ledger_type;comment:分类ID（仅分类预算有效）" json:"category_id"`
	CycleType    int8    `gorm:"column:cycle_type;type:tinyint;not null;comment:周期类型 1-月度 2-年度" json:"cycle_type"`
	BudgetAmount float64 `gorm:"column:budget_amount;type:decimal(16,2);not null;comment:预算金额" json:"budget_amount"`
	Year         int     `gorm:"column:year;type:int;not null;uniqueIndex:uk_user_ledger_type;index:idx_user_year;comment:年份（如：2026）" json:"year"`
	Month        *int8   `gorm:"column:month;type:tinyint;uniqueIndex:uk_user_ledger_type;comment:月份（仅月度预算有效，1-12）" json:"month"`
	UsedAmount   float64 `gorm:"column:used_amount;type:decimal(16,2);not null;default:0.00;comment:已使用金额" json:"used_amount"`
}

func (BizBudget) TableName() string {
	return "biz_budget"
}
