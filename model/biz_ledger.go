package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// JSONString JSON类型，适配ext_json字段
type JSONString map[string]interface{}

// Value 实现driver.Valuer接口
func (j JSONString) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan 实现sql.Scanner接口
func (j *JSONString) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	return json.Unmarshal(value.([]byte), j)
}

// BizLedger 账本表
type BizLedger struct {
	BaseModel
	LedgerName    string     `gorm:"column:ledger_name;type:varchar(50);not null;comment:账本名称" json:"ledger_name"`
	OwnerID       uint64     `gorm:"column:owner_id;type:bigint;not null;index:idx_owner;comment:账本创建人ID" json:"owner_id"`
	Description   string     `gorm:"column:description;type:varchar(255);comment:账本描述" json:"description"`
	Currency      string     `gorm:"column:currency;type:varchar(10);not null;default:'CNY';comment:默认币种" json:"currency"`
	MonthStartDay int8       `gorm:"column:month_start_day;type:tinyint;not null;default:1;comment:月度起始日" json:"month_start_day"`
	IsDefault     int8       `gorm:"column:is_default;type:tinyint;not null;default:0;index:idx_default;comment:是否默认账本" json:"is_default"`
	ExtJSON       JSONString `gorm:"column:ext_json;type:json;comment:扩展配置" json:"ext_json"`
}

func (BizLedger) TableName() string {
	return "biz_ledger"
}

// BizLedgerShare 账本共享表
type BizLedgerShare struct {
	BaseModel
	LedgerID   uint64     `gorm:"column:ledger_id;type:bigint;not null;uniqueIndex:uk_ledger_user;comment:账本ID" json:"ledger_id"`
	UserID     uint64     `gorm:"column:user_id;type:bigint;not null;uniqueIndex:uk_ledger_user;index:idx_user;comment:被共享用户ID" json:"user_id"`
	Permission int8       `gorm:"column:permission;type:tinyint;not null;default:1;comment:权限 1-只读 2-可编辑 3-管理员" json:"permission"`
	Status     int8       `gorm:"column:status;type:tinyint;not null;default:1;comment:状态 0-已拒绝 1-有效 2-已过期" json:"status"`
	ExpireTime *time.Time `gorm:"column:expire_time;type:datetime;comment:共享过期时间" json:"expire_time"`
}

func (BizLedgerShare) TableName() string {
	return "biz_ledger_share"
}
