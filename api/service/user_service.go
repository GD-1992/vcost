package service

import (
	"vcost/apperror"
	"vcost/crypto"
	"vcost/model"
	"vcost/utils"

	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct {
	db *gorm.DB
}

// NewUserService 创建用户服务
func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// GetUserByID 根据ID获取用户信息
func (s *UserService) GetUserByID(userID uint64) (*model.SysUser, error) {
	var user model.SysUser
	dbHelper := utils.NewDBHelper(s.db)
	exist, err := dbHelper.GetByID(&user, userID)
	if err != nil {
		return nil, err
	}
	if !exist {
		return nil, nil
	}
	return &user, nil
}

// UpdateUserInfo 更新用户信息
func (s *UserService) UpdateUserInfo(userID uint64, data map[string]interface{}) error {
	dbHelper := utils.NewDBHelper(s.db)
	return dbHelper.UpdateByID(&model.SysUser{}, userID, data)
}

// ChangePassword 修改密码
func (s *UserService) ChangePassword(userID uint64, oldPassword, newPassword string) error {
	// 获取用户信息
	var user model.SysUser
	dbHelper := utils.NewDBHelper(s.db)
	exist, err := dbHelper.GetByID(&user, userID)
	if err != nil {
		return apperror.NewDBError("获取用户信息失败", err)
	}
	if !exist {
		return apperror.NewBusinessError(0, "用户不存在", nil)
	}

	// 验证旧密码
	if !crypto.VerifyPassword(user.Password, oldPassword) {
		return apperror.NewBusinessError(0, "旧密码错误", nil)
	}

	// 加密新密码
	hashedPassword, err := crypto.EncryptPassword(newPassword)
	if err != nil {
		return apperror.NewBusinessError(0, "密码加密失败", err)
	}

	// 更新密码
	updateData := map[string]interface{}{
		"password": hashedPassword,
	}
	if err := dbHelper.UpdateByID(&model.SysUser{}, userID, updateData); err != nil {
		return apperror.NewDBError("更新密码失败", err)
	}

	return nil
}
