package dto

// StatOverviewReq 收支概览请求
type StatOverviewReq struct {
	LedgerID  uint64 `json:"ledger_id" form:"ledger_id"`   // 账本ID
	StartTime string `json:"start_time" form:"start_time"` // 开始时间
	EndTime   string `json:"end_time" form:"end_time"`     // 结束时间
}

// StatOverviewResp 收支概览响应
type StatOverviewResp struct {
	TodayIncome   float64 `json:"today_income"`   // 今日收入
	TodayExpense  float64 `json:"today_expense"`  // 今日支出
	WeekIncome    float64 `json:"week_income"`    // 本周收入
	WeekExpense   float64 `json:"week_expense"`   // 本周支出
	MonthIncome   float64 `json:"month_income"`   // 本月收入
	MonthExpense  float64 `json:"month_expense"`  // 本月支出
	YearIncome    float64 `json:"year_income"`    // 本年收入
	YearExpense   float64 `json:"year_expense"`   // 本年支出
	TotalBalance  float64 `json:"total_balance"`  // 账户总余额
	LedgerBalance float64 `json:"ledger_balance"` // 账本总余额
}

// StatCategoryReq 分类统计请求
type StatCategoryReq struct {
	LedgerID  uint64 `json:"ledger_id" form:"ledger_id"`   // 账本ID
	BillType  int8   `json:"bill_type" form:"bill_type"`   // 账单类型（1-收入，2-支出）
	StartTime string `json:"start_time" form:"start_time"` // 开始时间
	EndTime   string `json:"end_time" form:"end_time"`     // 结束时间
}

// CategoryStatItem 分类统计项
type CategoryStatItem struct {
	CategoryID   uint64  `json:"category_id"`   // 分类ID
	CategoryName string  `json:"category_name"` // 分类名称
	Amount       float64 `json:"amount"`        // 金额
	Percentage   float64 `json:"percentage"`    // 占比
}

// StatCategoryResp 分类统计响应
type StatCategoryResp struct {
	TotalAmount float64            `json:"total_amount"` // 总金额
	Items       []CategoryStatItem `json:"items"`        // 分类统计项
}

// StatAccountReq 账户统计请求
type StatAccountReq struct {
	LedgerID  uint64 `json:"ledger_id" form:"ledger_id"`   // 账本ID
	StartTime string `json:"start_time" form:"start_time"` // 开始时间
	EndTime   string `json:"end_time" form:"end_time"`     // 结束时间
}

// AccountStatItem 账户统计项
type AccountStatItem struct {
	AccountID   uint64  `json:"account_id"`   // 账户ID
	AccountName string  `json:"account_name"` // 账户名称
	Balance     float64 `json:"balance"`      // 余额
	Percentage  float64 `json:"percentage"`   // 占比
}

// StatAccountResp 账户统计响应
type StatAccountResp struct {
	TotalBalance float64           `json:"total_balance"` // 总余额
	Items        []AccountStatItem `json:"items"`         // 账户统计项
}
