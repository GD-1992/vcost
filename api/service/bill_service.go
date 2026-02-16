package service

import (
	"errors"
	"vcost/apperror"
	"vcost/model"
	"vcost/utils"

	"gorm.io/gorm"
)

// BillService 账单服务
type BillService struct {
	db *gorm.DB
}

// NewBillService 创建账单服务
func NewBillService(db *gorm.DB) *BillService {
	return &BillService{db: db}
}

// CreateBill 创建账单
func (s *BillService) CreateBill(bill *model.BizBill) error {
	dbHelper := utils.NewDBHelper(s.db)

	// 事务处理：创建账单并更新账户余额
	return dbHelper.Transaction(func(tx *gorm.DB) error {
		// 创建账单
		if err := tx.Create(bill).Error; err != nil {
			return apperror.NewDBError("创建账单失败", err)
		}

		// 更新账户余额
		switch bill.BillType {
		case 1: // 收入
			if err := tx.Model(&model.BizAccount{}).Where("id = ?", bill.AccountID).Update("balance", gorm.Expr("balance + ?", bill.Amount)).Error; err != nil {
				return apperror.NewDBError("更新账户余额失败", err)
			}
		case 2: // 支出
			if err := tx.Model(&model.BizAccount{}).Where("id = ?", bill.AccountID).Update("balance", gorm.Expr("balance - ?", bill.Amount)).Error; err != nil {
				return apperror.NewDBError("更新账户余额失败", err)
			}

			// 预算实时扣减（仅支出需要扣减预算）
			if err := s.updateBudgetUsedAmount(tx, bill); err != nil {
				// 预算扣减失败不影响账单创建，只记录错误
				// 实际项目中可以添加日志记录
			}
		case 3: // 转账
			if bill.TargetAccountID == nil {
				return gorm.ErrInvalidData
			}
			// 转出账户减余额
			if err := tx.Model(&model.BizAccount{}).Where("id = ?", bill.AccountID).Update("balance", gorm.Expr("balance - ?", bill.Amount)).Error; err != nil {
				return apperror.NewDBError("更新账户余额失败", err)
			}
			// 转入账户加余额
			if err := tx.Model(&model.BizAccount{}).Where("id = ?", *bill.TargetAccountID).Update("balance", gorm.Expr("balance + ?", bill.Amount)).Error; err != nil {
				return apperror.NewDBError("更新账户余额失败", err)
			}
		default:
			return nil
		}

		return nil
	})
}

// GetBillByID 根据ID获取账单信息
func (s *BillService) GetBillByID(billID uint64) (*model.BizBill, error) {
	var bill model.BizBill
	dbHelper := utils.NewDBHelper(s.db)
	exist, err := dbHelper.GetByID(&bill, billID)
	if err != nil {
		return nil, err
	}
	if !exist {
		return nil, nil
	}
	return &bill, nil
}

// QueryBill 查询账单列表
func (s *BillService) QueryBill(userID uint64, ledgerID uint64, billType int8, categoryID uint64, accountID uint64, startTime, endTime string, page, pageSize int) ([]model.BizBill, int64, error) {
	var bills []model.BizBill
	var total int64
	dbHelper := utils.NewDBHelper(s.db)

	// 构造查询条件
	cond := "user_id = ?"
	args := []interface{}{userID}

	if ledgerID > 0 {
		cond += " AND ledger_id = ?"
		args = append(args, ledgerID)
	}
	if billType > 0 {
		cond += " AND bill_type = ?"
		args = append(args, billType)
	}
	if categoryID > 0 {
		cond += " AND category_id = ?"
		args = append(args, categoryID)
	}
	if accountID > 0 {
		cond += " AND account_id = ?"
		args = append(args, accountID)
	}
	if startTime != "" && endTime != "" {
		cond += " AND bill_time BETWEEN ? AND ?"
		args = append(args, startTime, endTime)
	}

	err := dbHelper.PageByCond(&bills, &total, page, pageSize, cond, args, "bill_time DESC")
	return bills, total, err
}

// UpdateBill 更新账单
func (s *BillService) UpdateBill(billID uint64, data map[string]interface{}) error {
	dbHelper := utils.NewDBHelper(s.db)

	// 获取原账单信息
	var oldBill model.BizBill
	exist, err := dbHelper.GetByID(&oldBill, billID)
	if err != nil {
		return err
	}
	if !exist {
		return gorm.ErrRecordNotFound
	}

	// 事务处理：回滚原余额，更新账单，应用新余额
	return dbHelper.Transaction(func(tx *gorm.DB) error {
		// 先回滚原账单的余额
		switch oldBill.BillType {
		case 1: // 收入
			if err := tx.Model(&model.BizAccount{}).Where("id = ?", oldBill.AccountID).Update("balance", gorm.Expr("balance - ?", oldBill.Amount)).Error; err != nil {
				return apperror.NewDBError("回滚账户余额失败", err)
			}
		case 2: // 支出
			if err := tx.Model(&model.BizAccount{}).Where("id = ?", oldBill.AccountID).Update("balance", gorm.Expr("balance + ?", oldBill.Amount)).Error; err != nil {
				return apperror.NewDBError("回滚账户余额失败", err)
			}
		case 3: // 转账
			// 转回原转出账户
			if err := tx.Model(&model.BizAccount{}).Where("id = ?", oldBill.AccountID).Update("balance", gorm.Expr("balance + ?", oldBill.Amount)).Error; err != nil {
				return apperror.NewDBError("回滚账户余额失败", err)
			}
			// 转回原转入账户
			if oldBill.TargetAccountID != nil {
				if err := tx.Model(&model.BizAccount{}).Where("id = ?", *oldBill.TargetAccountID).Update("balance", gorm.Expr("balance - ?", oldBill.Amount)).Error; err != nil {
					return apperror.NewDBError("回滚账户余额失败", err)
				}
			}
		}

		// 更新账单信息
		if err := tx.Model(&model.BizBill{}).Where("id = ?", billID).Updates(data).Error; err != nil {
			return apperror.NewDBError("更新账单失败", err)
		}

		// 获取更新后的账单信息
		var newBill model.BizBill
		if err := tx.First(&newBill, billID).Error; err != nil {
			return apperror.NewDBError("获取更新后的账单失败", err)
		}

		// 应用新的余额变动
		switch newBill.BillType {
		case 1: // 收入
			return tx.Model(&model.BizAccount{}).Where("id = ?", newBill.AccountID).Update("balance", gorm.Expr("balance + ?", newBill.Amount)).Error
		case 2: // 支出
			return tx.Model(&model.BizAccount{}).Where("id = ?", newBill.AccountID).Update("balance", gorm.Expr("balance - ?", newBill.Amount)).Error
		case 3: // 转账
			newTargetAccountID := newBill.TargetAccountID
			if newTargetAccountID == nil {
				return gorm.ErrInvalidData
			}
			// 新转出账户减余额
			if err := tx.Model(&model.BizAccount{}).Where("id = ?", newBill.AccountID).Update("balance", gorm.Expr("balance - ?", newBill.Amount)).Error; err != nil {
				return apperror.NewDBError("更新账户余额失败", err)
			}
			// 新转入账户加余额
			if err := tx.Model(&model.BizAccount{}).Where("id = ?", *newTargetAccountID).Update("balance", gorm.Expr("balance + ?", newBill.Amount)).Error; err != nil {
				return apperror.NewDBError("更新账户余额失败", err)
			}
		}

		// 处理预算更新（仅支出需要处理预算）
		if oldBill.BillType == 2 {
			// 回滚原预算已使用金额
			if err := s.rollbackBudgetUsedAmount(tx, &oldBill); err != nil {
				// 预算回滚失败不影响账单更新，只记录错误
				// 实际项目中可以添加日志记录
			}
		}

		if newBill.BillType == 2 {
			// 应用新预算已使用金额
			if err := s.updateBudgetUsedAmount(tx, &newBill); err != nil {
				// 预算更新失败不影响账单更新，只记录错误
				// 实际项目中可以添加日志记录
			}
		}

		return nil
	})
}

// updateBudgetUsedAmount 更新预算已使用金额
func (s *BillService) updateBudgetUsedAmount(tx *gorm.DB, bill *model.BizBill) error {
	// 从账单时间获取年份和月份
	billTime := bill.BillTime
	year := billTime.Year()
	month := int8(billTime.Month())

	// 查询总预算（预算类型为1，分类ID为null）
	var totalBudget model.BizBudget
	result := tx.Where("user_id = ? AND ledger_id = ? AND budget_type = ? AND cycle_type = ? AND year = ? AND month = ? AND category_id IS NULL",
		bill.UserID, bill.LedgerID, 1, 1, year, month).First(&totalBudget)
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return apperror.NewDBError("查询总预算失败", result.Error)
	}

	// 更新总预算已使用金额
	if result.RowsAffected > 0 {
		if err := tx.Model(&model.BizBudget{}).Where("id = ?", totalBudget.ID).Update("used_amount", gorm.Expr("used_amount + ?", bill.Amount)).Error; err != nil {
			return apperror.NewDBError("更新总预算已使用金额失败", err)
		}
	}

	// 查询分类预算（预算类型为2，分类ID为账单分类ID）
	var categoryBudget model.BizBudget
	result = tx.Where("user_id = ? AND ledger_id = ? AND budget_type = ? AND cycle_type = ? AND year = ? AND month = ? AND category_id = ?",
		bill.UserID, bill.LedgerID, 2, 1, year, month, bill.CategoryID).First(&categoryBudget)
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return apperror.NewDBError("查询分类预算失败", result.Error)
	}

	// 更新分类预算已使用金额
	if result.RowsAffected > 0 {
		if err := tx.Model(&model.BizBudget{}).Where("id = ?", categoryBudget.ID).Update("used_amount", gorm.Expr("used_amount + ?", bill.Amount)).Error; err != nil {
			return apperror.NewDBError("更新分类预算已使用金额失败", err)
		}
	}

	return nil
}

// DeleteBill 删除账单
func (s *BillService) DeleteBill(billID uint64) error {
	dbHelper := utils.NewDBHelper(s.db)

	// 获取账单信息
	var bill model.BizBill
	exist, err := dbHelper.GetByID(&bill, billID)
	if err != nil {
		return err
	}
	if !exist {
		return gorm.ErrRecordNotFound
	}

	// 事务处理：删除账单并回滚余额
	return dbHelper.Transaction(func(tx *gorm.DB) error {
		// 软删除账单
		if err := tx.Model(&model.BizBill{}).Where("id = ?", billID).Update("deleted", 1).Error; err != nil {
			return apperror.NewDBError("删除账单失败", err)
		}

		// 回滚账户余额
		switch bill.BillType {
		case 1: // 收入
			if err := tx.Model(&model.BizAccount{}).Where("id = ?", bill.AccountID).Update("balance", gorm.Expr("balance - ?", bill.Amount)).Error; err != nil {
				return apperror.NewDBError("回滚账户余额失败", err)
			}
		case 2: // 支出
			if err := tx.Model(&model.BizAccount{}).Where("id = ?", bill.AccountID).Update("balance", gorm.Expr("balance + ?", bill.Amount)).Error; err != nil {
				return apperror.NewDBError("回滚账户余额失败", err)
			}

			// 回滚预算已使用金额
			if err := s.rollbackBudgetUsedAmount(tx, &bill); err != nil {
				// 预算回滚失败不影响账单删除，只记录错误
				// 实际项目中可以添加日志记录
			}
		case 3: // 转账
			// 转回转出账户
			if err := tx.Model(&model.BizAccount{}).Where("id = ?", bill.AccountID).Update("balance", gorm.Expr("balance + ?", bill.Amount)).Error; err != nil {
				return apperror.NewDBError("回滚账户余额失败", err)
			}
			// 转回转入账户
			if bill.TargetAccountID != nil {
				if err := tx.Model(&model.BizAccount{}).Where("id = ?", *bill.TargetAccountID).Update("balance", gorm.Expr("balance - ?", bill.Amount)).Error; err != nil {
					return apperror.NewDBError("回滚账户余额失败", err)
				}
			}
		}

		return nil
	})
}

// rollbackBudgetUsedAmount 回滚预算已使用金额
func (s *BillService) rollbackBudgetUsedAmount(tx *gorm.DB, bill *model.BizBill) error {
	// 从账单时间获取年份和月份
	billTime := bill.BillTime
	year := billTime.Year()
	month := int8(billTime.Month())

	// 查询总预算（预算类型为1，分类ID为null）
	var totalBudget model.BizBudget
	result := tx.Where("user_id = ? AND ledger_id = ? AND budget_type = ? AND cycle_type = ? AND year = ? AND month = ? AND category_id IS NULL",
		bill.UserID, bill.LedgerID, 1, 1, year, month).First(&totalBudget)
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return apperror.NewDBError("查询总预算失败", result.Error)
	}

	// 回滚总预算已使用金额
	if result.RowsAffected > 0 {
		if err := tx.Model(&model.BizBudget{}).Where("id = ?", totalBudget.ID).Update("used_amount", gorm.Expr("used_amount - ?", bill.Amount)).Error; err != nil {
			return apperror.NewDBError("回滚总预算已使用金额失败", err)
		}
	}

	// 查询分类预算（预算类型为2，分类ID为账单分类ID）
	var categoryBudget model.BizBudget
	result = tx.Where("user_id = ? AND ledger_id = ? AND budget_type = ? AND cycle_type = ? AND year = ? AND month = ? AND category_id = ?",
		bill.UserID, bill.LedgerID, 2, 1, year, month, bill.CategoryID).First(&categoryBudget)
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return apperror.NewDBError("查询分类预算失败", result.Error)
	}

	// 回滚分类预算已使用金额
	if result.RowsAffected > 0 {
		if err := tx.Model(&model.BizBudget{}).Where("id = ?", categoryBudget.ID).Update("used_amount", gorm.Expr("used_amount - ?", bill.Amount)).Error; err != nil {
			return apperror.NewDBError("回滚分类预算已使用金额失败", err)
		}
	}

	return nil
}
