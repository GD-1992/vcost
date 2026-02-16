package model

import "time"

// BizCycleBill 周期账单表
type BizCycleBill struct {
	BaseModel
	UserID          uint64     `gorm:"column:user_id;type:bigint;not null;index:idx_user;comment:用户ID" json:"user_id"`
	LedgerID        uint64     `gorm:"column:ledger_id;type:bigint;not null;comment:账本ID" json:"ledger_id"`
	BillType        int8       `gorm:"column:bill_type;type:tinyint;not null;comment:账单类型 1-收入 2-支出 3-转账 4-债务 5-报销 6-退款 7-手续费 8-优惠券" json:"bill_type"`
	CategoryID      uint64     `gorm:"column:category_id;type:bigint;not null;comment:分类ID" json:"category_id"`
	AccountID       uint64     `gorm:"column:account_id;type:bigint;not null;comment:账户ID" json:"account_id"`
	TargetAccountID *uint64    `gorm:"column:target_account_id;type:bigint;comment:目标账户ID（仅转账有效）" json:"target_account_id"`
	Amount          float64    `gorm:"column:amount;type:decimal(16,2);not null;comment:金额" json:"amount"`
	CycleType       int8       `gorm:"column:cycle_type;type:tinyint;not null;comment:周期类型 1-每日 2-每周 3-每月 4-每年 5-自定义间隔" json:"cycle_type"`
	CycleInterval   int        `gorm:"column:cycle_interval;type:int;not null;default:1;comment:周期间隔（如：每2周则为2）" json:"cycle_interval"`
	StartTime       time.Time  `gorm:"column:start_time;type:datetime;not null;comment:开始时间" json:"start_time"`
	EndTime         *time.Time `gorm:"column:end_time;type:datetime;comment:结束时间（永久则为NULL）" json:"end_time"`
	ExecuteDay      string     `gorm:"column:execute_day;type:varchar(50);comment:执行日（每月：1,15；每周：1,3 代表周一/周三）" json:"execute_day"`
	Status          int8       `gorm:"column:status;type:tinyint;not null;default:1;index:idx_status;comment:状态 0-暂停 1-运行中" json:"status"`
	Remark          string     `gorm:"column:remark;type:varchar(500);comment:备注" json:"remark"`
}

func (BizCycleBill) TableName() string {
	return "biz_cycle_bill"
}
