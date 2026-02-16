package service

import (
	"vcost/apperror"
	"vcost/model"
	"vcost/utils"

	"gorm.io/gorm"
)

// InstallmentService 分期账单服务
type InstallmentService struct {
	db *gorm.DB
}

// NewInstallmentService 创建分期账单服务
func NewInstallmentService(db *gorm.DB) *InstallmentService {
	return &InstallmentService{db: db}
}

// CreateInstallment 创建分期账单
func (s *InstallmentService) CreateInstallment(installment *model.BizInstallment) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.Create(installment); err != nil {
		return apperror.NewDBError("创建分期账单失败", err)
	}
	return nil
}

// GetInstallmentByID 根据ID获取分期账单
func (s *InstallmentService) GetInstallmentByID(installmentID uint64) (*model.BizInstallment, error) {
	var installment model.BizInstallment
	dbHelper := utils.NewDBHelper(s.db)
	exist, err := dbHelper.GetByID(&installment, installmentID)
	if err != nil {
		return nil, apperror.NewDBError("获取分期账单失败", err)
	}
	if !exist {
		return nil, nil
	}
	return &installment, nil
}

// QueryInstallment 查询分期账单列表
func (s *InstallmentService) QueryInstallment(userID, ledgerID uint64, status int8, page, pageSize int) ([]model.BizInstallment, int64, error) {
	var installments []model.BizInstallment
	var total int64
	dbHelper := utils.NewDBHelper(s.db)

	// 构造查询条件
	cond := "user_id = ?"
	args := []interface{}{userID}

	if ledgerID > 0 {
		cond += " AND ledger_id = ?"
		args = append(args, ledgerID)
	}
	if status >= 0 {
		cond += " AND status = ?"
		args = append(args, status)
	}

	err := dbHelper.PageByCond(&installments, &total, page, pageSize, cond, args, "created_at DESC")
	if err != nil {
		return installments, total, apperror.NewDBError("查询分期账单失败", err)
	}
	return installments, total, nil
}

// RepayInstallment 分期还款
func (s *InstallmentService) RepayInstallment(installmentID uint64, amount float64) error {
	dbHelper := utils.NewDBHelper(s.db)

	// 获取分期账单信息
	var installment model.BizInstallment
	exist, err := dbHelper.GetByID(&installment, installmentID)
	if err != nil {
		return apperror.NewDBError("获取分期账单失败", err)
	}
	if !exist {
		return gorm.ErrRecordNotFound
	}

	// 事务处理：扣减账户余额，更新分期账单状态
	return dbHelper.Transaction(func(tx *gorm.DB) error {
		// 扣减账户余额
		if err := tx.Model(&model.BizAccount{}).Where("id = ?", installment.PayAccountID).Update("balance", gorm.Expr("balance - ?", amount)).Error; err != nil {
			return apperror.NewDBError("更新账户余额失败", err)
		}

		// 更新分期账单
		newPeriod := installment.CurrentPeriod + 1
		newStatus := int8(1) // 还款中
		if newPeriod >= installment.TotalPeriod {
			newStatus = 0 // 已结束
		}

		if err := tx.Model(&model.BizInstallment{}).Where("id = ?", installmentID).Updates(map[string]interface{}{
			"current_period": newPeriod,
			"status":         newStatus,
		}).Error; err != nil {
			return apperror.NewDBError("更新分期账单状态失败", err)
		}
		return nil
	})
}

// UpdateInstallment 更新分期账单
func (s *InstallmentService) UpdateInstallment(installmentID uint64, data map[string]interface{}) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.UpdateByCond(&model.BizInstallment{}, data, "id = ?", installmentID); err != nil {
		return apperror.NewDBError("更新分期账单失败", err)
	}
	return nil
}

// DeleteInstallment 删除分期账单
func (s *InstallmentService) DeleteInstallment(installmentID uint64) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.Delete(&model.BizInstallment{}, installmentID); err != nil {
		return apperror.NewDBError("删除分期账单失败", err)
	}
	return nil
}
