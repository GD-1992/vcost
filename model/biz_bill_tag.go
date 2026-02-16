package model

// BizBillTag 账单标签关联表
type BizBillTag struct {
	BaseModel
	BillID uint64 `gorm:"column:bill_id;type:bigint;not null;uniqueIndex:uk_bill_tag;comment:账单ID" json:"bill_id"`
	TagID  uint64 `gorm:"column:tag_id;type:bigint;not null;uniqueIndex:uk_bill_tag;index:idx_tag;comment:标签ID" json:"tag_id"`
}

func (BizBillTag) TableName() string {
	return "biz_bill_tag"
}
