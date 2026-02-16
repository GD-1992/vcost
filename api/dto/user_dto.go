package dto

import "time"

// RefreshTokenReq 刷新令牌请求
type RefreshTokenReq struct {
	RefreshToken string `json:"refresh_token" validate:"required"` // 刷新令牌
}

// RefreshTokenResp 刷新令牌响应
type RefreshTokenResp struct {
	AccessToken string `json:"access_token"` // 新的访问令牌
	ExpireIn    int64  `json:"expire_in"`    // 过期时间（秒）
}

// UserLoginReq 登录请求
type UserLoginReq struct {
	Username string `json:"username" validate:"required"` // 用户名/手机号
	Password string `json:"password" validate:"required"` // 密码
}

// UserLoginResp 登录响应结构体，新增过期时间字段
type UserLoginResp struct {
	Token            string     `json:"token"`              // 访问令牌
	RefreshToken     string     `json:"refresh_token"`      // 刷新令牌
	UserID           uint64     `json:"user_id"`            // 用户ID
	Nickname         string     `json:"nickname"`           // 昵称
	MemberType       int8       `json:"member_type"`        // 会员类型
	MemberExpireTime *time.Time `json:"member_expire_time"` // 会员过期时间
	ExpireIn         int64      `json:"expire_in"`          // 访问令牌过期时间（秒）
}

// UserRegisterReq 注册请求
type UserRegisterReq struct {
	Username string `json:"username" validate:"required,min=6,max=50"` // 用户名/手机号
	Password string `json:"password" validate:"required,min=6,max=20"` // 密码
	Nickname string `json:"nickname" validate:"required,max=50"`       // 昵称
	Phone    string `json:"phone" validate:"omitempty,len=11"`         // 手机号
}

// UserInfoResp 用户信息响应
type UserInfoResp struct {
	UserID           uint64     `json:"user_id"`
	Username         string     `json:"username"`
	Nickname         string     `json:"nickname"`
	Avatar           string     `json:"avatar"`
	Email            string     `json:"email"`
	Phone            string     `json:"phone"`
	MemberType       int8       `json:"member_type"`
	MemberExpireTime *time.Time `json:"member_expire_time"`
	Status           int8       `json:"status"`
	CreateTime       time.Time  `json:"create_time"`
}

// UserUpdateReq 更新用户信息请求
type UserUpdateReq struct {
	Nickname string `json:"nickname" validate:"omitempty,max=50"` // 昵称
	Avatar   string `json:"avatar" validate:"omitempty,url"`      // 头像URL
	Email    string `json:"email" validate:"omitempty,email"`     // 邮箱
	Phone    string `json:"phone" validate:"omitempty,len=11"`    // 手机号
}

// ChangePasswordReq 修改密码请求
type ChangePasswordReq struct {
	OldPassword string `json:"old_password" validate:"required,min=8"` // 旧密码
	NewPassword string `json:"new_password" validate:"required,min=8"` // 新密码
}

// MemberRechargeReq 会员充值请求
type MemberRechargeReq struct {
	MemberType int8 `json:"member_type" validate:"required,oneof=1 2 3"` // 1-月度 2-年度 3-终身
}
