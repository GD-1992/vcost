package dto

// AccountCreateReq 创建账户请求
type AccountCreateReq struct {
	AccountName    string  `json:"account_name" validate:"required,max=50"`              // 账户名称
	AccountType    int8    `json:"account_type" validate:"required,oneof=1 2 3 4 5 6 7"` // 账户类型 1-现金 2-储蓄卡 3-信用卡 4-支付宝 5-微信 6-储值卡 7-其他
	Currency       string  `json:"currency" validate:"required,max=10"`                  // 币种
	InitialBalance float64 `json:"initial_balance" validate:"min=0"`                     // 初始余额
	CreditLimit    float64 `json:"credit_limit" validate:"omitempty,min=0"`              // 信用卡额度
	Remark         string  `json:"remark" validate:"omitempty,max=255"`                  // 备注
	Sort           int     `json:"sort" validate:"omitempty,min=0"`                      // 排序
}

// AccountUpdateReq 更新账户请求
type AccountUpdateReq struct {
	AccountName string `json:"account_name" validate:"required,max=50"`              // 账户名称
	AccountType int8   `json:"account_type" validate:"required,oneof=1 2 3 4 5 6 7"` // 账户类型 1-现金 2-储蓄卡 3-信用卡 4-支付宝 5-微信 6-储值卡 7-其他
	Currency    string `json:"currency" validate:"required,max=10"`                  // 币种
	Remark      string `json:"remark" validate:"omitempty,max=255"`                  // 备注
	Sort        int    `json:"sort" validate:"omitempty,min=0"`                      // 排序
}

// AccountResp 账户响应
type AccountResp struct {
	ID          uint64  `json:"id"`           // 账户ID
	AccountName string  `json:"account_name"` // 账户名称
	AccountType int8    `json:"account_type"` // 账户类型
	Currency    string  `json:"currency"`     // 币种
	Balance     float64 `json:"balance"`      // 当前余额
	CreditLimit float64 `json:"credit_limit"` // 信用卡额度
	Remark      string  `json:"remark"`       // 备注
	Sort        int     `json:"sort"`         // 排序
	CreateTime  string  `json:"create_time"`  // 创建时间
	UpdateTime  string  `json:"update_time"`  // 更新时间
}
