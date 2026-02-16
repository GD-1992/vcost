package model

import "time"

// BizInstallment 分期账单表
type BizInstallment struct {
	BaseModel
	UserID          uint64    `gorm:"column:user_id;type:bigint;not null;index:idx_user;comment:用户ID" json:"user_id"`
	LedgerID        uint64    `gorm:"column:ledger_id;type:bigint;not null;comment:账本ID" json:"ledger_id"`
	InstallmentName string    `gorm:"column:installment_name;type:varchar(50);not null;comment:分期名称（如：手机分期）" json:"installment_name"`
	TotalAmount     float64   `gorm:"column:total_amount;type:decimal(16,2);not null;comment:分期总金额" json:"total_amount"`
	TotalPeriod     int       `gorm:"column:total_period;type:int;not null;comment:总期数" json:"total_period"`
	CurrentPeriod   int       `gorm:"column:current_period;type:int;not null;default:0;comment:已还期数" json:"current_period"`
	PeriodAmount    float64   `gorm:"column:period_amount;type:decimal(16,2);not null;comment:每期金额" json:"period_amount"`
	StartTime       time.Time `gorm:"column:start_time;type:datetime;not null;comment:开始时间" json:"start_time"`
	PayAccountID    uint64    `gorm:"column:pay_account_id;type:bigint;not null;comment:还款账户ID" json:"pay_account_id"`
	Status          int8      `gorm:"column:status;type:tinyint;not null;default:1;index:idx_status;comment:状态 0-已结束 1-还款中 2-暂停" json:"status"`
}

func (BizInstallment) TableName() string {
	return "biz_installment"
}
