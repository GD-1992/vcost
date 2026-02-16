package model

import (
	"time"
)

// BizBill 账单主表
type BizBill struct {
	BaseModel
	UserID          uint64    `gorm:"column:user_id;type:bigint;not null;index:idx_user_ledger;comment:用户ID" json:"user_id"`
	LedgerID        uint64    `gorm:"column:ledger_id;type:bigint;not null;index:idx_user_ledger;comment:账本ID" json:"ledger_id"`
	BillType        int8      `gorm:"column:bill_type;type:tinyint;not null;comment:账单类型 1-收入 2-支出 3-转账 4-债务 5-报销 6-退款 7-手续费 8-优惠券" json:"bill_type"`
	CategoryID      uint64    `gorm:"column:category_id;type:bigint;not null;index:idx_category;comment:分类ID" json:"category_id"`
	AccountID       uint64    `gorm:"column:account_id;type:bigint;not null;index:idx_account;comment:账户ID" json:"account_id"`
	TargetAccountID *uint64   `gorm:"column:target_account_id;type:bigint;comment:目标账户ID" json:"target_account_id"`
	Amount          float64   `gorm:"column:amount;type:decimal(16,2);not null;comment:金额" json:"amount"`
	Currency        string    `gorm:"column:currency;type:varchar(10);not null;default:'CNY';comment:币种" json:"currency"`
	BillTime        time.Time `gorm:"column:bill_time;type:datetime;not null;index:idx_bill_time;comment:记账时间" json:"bill_time"`
	Remark          string    `gorm:"column:remark;type:varchar(500);comment:备注" json:"remark"`
	BillImg         string    `gorm:"column:bill_img;type:varchar(255);comment:账单图片URL" json:"bill_img"`
	IsCycle         int8      `gorm:"column:is_cycle;type:tinyint;not null;default:0;comment:是否周期账单" json:"is_cycle"`
	CycleID         *uint64   `gorm:"column:cycle_id;type:bigint;comment:周期账单ID" json:"cycle_id"`
	IsInstallment   int8      `gorm:"column:is_installment;type:tinyint;not null;default:0;comment:是否分期" json:"is_installment"`
	InstallmentID   *uint64   `gorm:"column:installment_id;type:bigint;comment:分期账单ID" json:"installment_id"`
}

func (BizBill) TableName() string {
	return "biz_bill"
}
