package model

import "time"

// SysBackup 数据备份表
type SysBackup struct {
	BaseModel
	UserID     uint64     `gorm:"column:user_id;type:bigint;not null;index:idx_user;comment:用户ID" json:"user_id"`
	BackupType int8       `gorm:"column:backup_type;type:tinyint;not null;comment:备份类型 1-手动备份 2-自动备份 3-数据导出" json:"backup_type"`
	BackupURL  string     `gorm:"column:backup_url;type:varchar(255);not null;comment:备份文件URL" json:"backup_url"`
	BackupSize uint64     `gorm:"column:backup_size;type:bigint;comment:备份文件大小（字节）" json:"backup_size"`
	BackupTime time.Time  `gorm:"column:backup_time;type:datetime;not null;default:CURRENT_TIMESTAMP;index:idx_backup_time;comment:备份时间" json:"backup_time"`
	ExpireTime *time.Time `gorm:"column:expire_time;type:datetime;comment:过期时间（永久则为NULL）" json:"expire_time"`
}

func (SysBackup) TableName() string {
	return "sys_backup"
}
