package service

import (
	"vcost/apperror"
	"vcost/model"
	"vcost/utils"

	"gorm.io/gorm"
)

// CycleBillService 周期账单服务
type CycleBillService struct {
	db *gorm.DB
}

// NewCycleBillService 创建周期账单服务
func NewCycleBillService(db *gorm.DB) *CycleBillService {
	return &CycleBillService{db: db}
}

// CreateCycleBill 创建周期账单
func (s *CycleBillService) CreateCycleBill(cycleBill *model.BizCycleBill) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.Create(cycleBill); err != nil {
		return apperror.NewDBError("创建周期账单失败", err)
	}
	return nil
}

// GetCycleBillByID 根据ID获取周期账单
func (s *CycleBillService) GetCycleBillByID(cycleBillID uint64) (*model.BizCycleBill, error) {
	var cycleBill model.BizCycleBill
	dbHelper := utils.NewDBHelper(s.db)
	exist, err := dbHelper.GetByID(&cycleBill, cycleBillID)
	if err != nil {
		return nil, apperror.NewDBError("获取周期账单失败", err)
	}
	if !exist {
		return nil, nil
	}
	return &cycleBill, nil
}

// QueryCycleBill 查询周期账单列表
func (s *CycleBillService) QueryCycleBill(userID, ledgerID uint64, status int8, page, pageSize int) ([]model.BizCycleBill, int64, error) {
	var cycleBills []model.BizCycleBill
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

	err := dbHelper.PageByCond(&cycleBills, &total, page, pageSize, cond, args, "created_at DESC")
	if err != nil {
		return cycleBills, total, apperror.NewDBError("查询周期账单失败", err)
	}
	return cycleBills, total, nil
}

// UpdateCycleBillStatus 更新周期账单状态
func (s *CycleBillService) UpdateCycleBillStatus(cycleBillID uint64, data map[string]interface{}) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.UpdateByCond(&model.BizCycleBill{}, data, "id = ?", cycleBillID); err != nil {
		return apperror.NewDBError("更新周期账单状态失败", err)
	}
	return nil
}

// DeleteCycleBill 删除周期账单
func (s *CycleBillService) DeleteCycleBill(cycleBillID uint64) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.Delete(&model.BizCycleBill{}, cycleBillID); err != nil {
		return apperror.NewDBError("删除周期账单失败", err)
	}
	return nil
}
