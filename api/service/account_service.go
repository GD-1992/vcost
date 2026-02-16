package service

import (
	"vcost/apperror"
	"vcost/model"
	"vcost/utils"

	"gorm.io/gorm"
)

// AccountService 账户服务
type AccountService struct {
	db *gorm.DB
}

// NewAccountService 创建账户服务
func NewAccountService(db *gorm.DB) *AccountService {
	return &AccountService{db: db}
}

// CreateAccount 创建账户
func (s *AccountService) CreateAccount(account *model.BizAccount) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.Create(account); err != nil {
		return apperror.NewDBError("创建账户失败", err)
	}
	return nil
}

// UpdateAccount 更新账户信息
func (s *AccountService) UpdateAccount(accountID uint64, data map[string]interface{}) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.UpdateByID(&model.BizAccount{}, accountID, data); err != nil {
		return apperror.NewDBError("更新账户信息失败", err)
	}
	return nil
}

// DeleteAccount 删除账户
func (s *AccountService) DeleteAccount(accountID uint64) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.SoftDelete(&model.BizAccount{}, accountID); err != nil {
		return apperror.NewDBError("删除账户失败", err)
	}
	return nil
}

// HasBill 检查账户是否有交易记录
func (s *AccountService) HasBill(accountID uint64) (bool, error) {
	var count int64
	if err := s.db.Model(&model.BizBill{}).Where("(account_id = ? OR target_account_id = ?) AND deleted = 0", accountID, accountID).Count(&count).Error; err != nil {
		return false, apperror.NewDBError("检查账户交易记录失败", err)
	}
	return count > 0, nil
}

// CheckAccountExist 检查账户名称是否已存在
func (s *AccountService) CheckAccountExist(userID uint64, accountName string) (bool, error) {
	var account model.BizAccount
	dbHelper := utils.NewDBHelper(s.db)
	exist, err := dbHelper.GetByCond(&account, "owner_id = ? AND account_name = ?", userID, accountName)
	if err != nil {
		return false, apperror.NewDBError("检查账户名称失败", err)
	}
	return exist, nil
}

// CheckAccountExistExclude 检查账户名称是否已存在（排除指定账户）
func (s *AccountService) CheckAccountExistExclude(userID uint64, accountName string, excludeID uint64) (bool, error) {
	var account model.BizAccount
	dbHelper := utils.NewDBHelper(s.db)
	exist, err := dbHelper.GetByCond(&account, "user_id = ? AND account_name = ? AND id != ? AND deleted = 0", userID, accountName, excludeID)
	if err != nil {
		return false, apperror.NewDBError("检查账户名称失败", err)
	}
	return exist, nil
}

// GetAccountByID 根据ID和用户ID获取账户信息
func (s *AccountService) GetAccountByID(accountID, userID uint64) (*model.BizAccount, error) {
	var account model.BizAccount
	dbHelper := utils.NewDBHelper(s.db)
	exist, err := dbHelper.GetByCond(&account, "id = ? AND user_id = ?", accountID, userID)
	if err != nil {
		return nil, apperror.NewDBError("获取账户信息失败", err)
	}
	if !exist {
		return nil, nil
	}
	return &account, nil
}

// ListAccount 获取账户列表并计算总余额
func (s *AccountService) ListAccount(userID uint64, accountType int) ([]model.BizAccount, float64, error) {
	var accounts []model.BizAccount
	dbHelper := utils.NewDBHelper(s.db)

	cond := "user_id = ? AND deleted = 0"
	args := []interface{}{userID}

	if accountType > 0 {
		cond += " AND account_type = ?"
		args = append(args, accountType)
	}

	err := dbHelper.GetAllByCond(&accounts, cond, args...)
	if err != nil {
		return nil, 0, apperror.NewDBError("获取账户列表失败", err)
	}

	// 计算总余额
	totalBalance := 0.0
	for _, account := range accounts {
		totalBalance += account.Balance
	}

	return accounts, totalBalance, nil
}

// UpdateAccountBalance 更新账户余额
func (s *AccountService) UpdateAccountBalance(accountID uint64, amount float64) error {
	if err := s.db.Model(&model.BizAccount{}).Where("id = ?", accountID).Update("balance", gorm.Expr("balance + ?", amount)).Error; err != nil {
		return apperror.NewDBError("更新账户余额失败", err)
	}
	return nil
}
