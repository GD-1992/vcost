package model

// BizAccount 资产账户表
type BizAccount struct {
	BaseModel
	UserID      uint64  `gorm:"column:user_id;type:bigint;not null;index:idx_user;index:idx_type;comment:用户ID" json:"user_id"`
	AccountName string  `gorm:"column:account_name;type:varchar(50);not null;comment:账户名称" json:"account_name"`
	AccountType int8    `gorm:"column:account_type;type:tinyint;not null;index:idx_type;comment:账户类型 1-现金 2-储蓄卡 3-信用卡 4-支付宝 5-微信 6-储值卡 7-其他" json:"account_type"`
	Currency    string  `gorm:"column:currency;type:varchar(10);not null;default:'CNY';comment:币种" json:"currency"`
	Balance     float64 `gorm:"column:balance;type:decimal(16,2);not null;default:0.00;comment:账户余额" json:"balance"`
	CreditLimit float64 `gorm:"column:credit_limit;type:decimal(16,2);default:0.00;comment:信用卡额度" json:"credit_limit"`
	Remark      string  `gorm:"column:remark;type:varchar(255);comment:备注" json:"remark"`
	Sort        int     `gorm:"column:sort;type:int;not null;default:0;comment:排序" json:"sort"`
}

func (BizAccount) TableName() string {
	return "biz_account"
}
