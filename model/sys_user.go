package model

import (
	"time"
)

// SysUser 系统用户表
type SysUser struct {
	BaseModel
	Username         string     `gorm:"column:username;type:varchar(50);not null;uniqueIndex:uk_username;comment:用户名/手机号" json:"username"`
	Password         string     `gorm:"column:password;type:varchar(100);comment:加密密码" json:"-"` // 返回时隐藏
	Nickname         string     `gorm:"column:nickname;type:varchar(50);comment:用户昵称" json:"nickname"`
	Avatar           string     `gorm:"column:avatar;type:varchar(255);comment:头像URL" json:"avatar"`
	Email            string     `gorm:"column:email;type:varchar(100);comment:邮箱" json:"email"`
	Phone            string     `gorm:"column:phone;type:varchar(20);comment:手机号" json:"phone"`
	MemberType       int8       `gorm:"column:member_type;type:tinyint;not null;default:0;index:idx_member;comment:会员类型 0-免费 1-月度 2-年度 3-终身" json:"member_type"`
	MemberExpireTime *time.Time `gorm:"column:member_expire_time;type:datetime;index:idx_member;comment:会员过期时间" json:"member_expire_time"`
	Status           int8       `gorm:"column:status;type:tinyint;not null;default:1;index:idx_status;comment:状态 0-禁用 1-正常" json:"status"`
	LastLoginTime    *time.Time `gorm:"column:last_login_time;type:datetime;comment:最后登录时间" json:"last_login_time"`
}

// TableName 自定义表名
func (SysUser) TableName() string {
	return "sys_user"
}
