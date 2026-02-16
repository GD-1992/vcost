package model

import "time"

// SysMemberOrder 会员订单表
type SysMemberOrder struct {
	BaseModel
	UserID     uint64     `gorm:"column:user_id;type:bigint;not null;index:idx_user;comment:用户ID" json:"user_id"`
	OrderNo    string     `gorm:"column:order_no;type:varchar(50);not null;uniqueIndex:uk_order_no;comment:订单编号" json:"order_no"`
	MemberType int8       `gorm:"column:member_type;type:tinyint;not null;comment:会员类型 0-免费 1-月度 2-年度 3-终身" json:"member_type"`
	Amount     float64    `gorm:"column:amount;type:decimal(10,2);not null;comment:支付金额" json:"amount"`
	PayType    *int8      `gorm:"column:pay_type;type:tinyint;comment:支付方式 1-微信 2-支付宝 3-苹果内购" json:"pay_type"`
	PayStatus  int8       `gorm:"column:pay_status;type:tinyint;not null;default:0;index:idx_pay_status;comment:支付状态 0-未支付 1-已支付 2-已退款" json:"pay_status"`
	PayTime    *time.Time `gorm:"column:pay_time;type:datetime;comment:支付时间" json:"pay_time"`
	ExpireTime *time.Time `gorm:"column:expire_time;type:datetime;comment:会员过期时间" json:"expire_time"`
}

func (SysMemberOrder) TableName() string {
	return "sys_member_order"
}
