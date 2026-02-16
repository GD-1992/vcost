package service

import (
	"vcost/apperror"
	"vcost/model"
	"vcost/utils"

	"gorm.io/gorm"
)

// BudgetService 预算服务
type BudgetService struct {
	db *gorm.DB
}

// NewBudgetService 创建预算服务
func NewBudgetService(db *gorm.DB) *BudgetService {
	return &BudgetService{db: db}
}

// CreateBudget 创建预算
func (s *BudgetService) CreateBudget(budget *model.BizBudget) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.Create(budget); err != nil {
		return apperror.NewDBError("创建预算失败", err)
	}
	return nil
}

// GetBudgetByID 根据ID获取预算
func (s *BudgetService) GetBudgetByID(budgetID uint64) (*model.BizBudget, error) {
	var budget model.BizBudget
	dbHelper := utils.NewDBHelper(s.db)
	exist, err := dbHelper.GetByID(&budget, budgetID)
	if err != nil {
		return nil, apperror.NewDBError("获取预算失败", err)
	}
	if !exist {
		return nil, nil
	}
	return &budget, nil
}

// QueryBudget 查询预算列表
func (s *BudgetService) QueryBudget(userID, ledgerID uint64, budgetType, cycleType int8, year int, month int8, page, pageSize int) ([]model.BizBudget, int64, error) {
	var budgets []model.BizBudget
	var total int64
	dbHelper := utils.NewDBHelper(s.db)

	// 构造查询条件
	cond := "user_id = ?"
	args := []interface{}{userID}

	if ledgerID > 0 {
		cond += " AND ledger_id = ?"
		args = append(args, ledgerID)
	}
	if budgetType > 0 {
		cond += " AND budget_type = ?"
		args = append(args, budgetType)
	}
	if cycleType > 0 {
		cond += " AND cycle_type = ?"
		args = append(args, cycleType)
	}
	if year > 0 {
		cond += " AND year = ?"
		args = append(args, year)
	}
	if month > 0 {
		cond += " AND month = ?"
		args = append(args, month)
	}

	err := dbHelper.PageByCond(&budgets, &total, page, pageSize, cond, args, "year DESC, month DESC")
	if err != nil {
		return budgets, total, apperror.NewDBError("查询预算失败", err)
	}
	return budgets, total, nil
}

// UpdateBudget 更新预算
func (s *BudgetService) UpdateBudget(budgetID uint64, data map[string]interface{}) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.UpdateByCond(&model.BizBudget{}, data, "id = ?", budgetID); err != nil {
		return apperror.NewDBError("更新预算失败", err)
	}
	return nil
}

// DeleteBudget 删除预算
func (s *BudgetService) DeleteBudget(budgetID uint64) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.Delete(&model.BizBudget{}, budgetID); err != nil {
		return apperror.NewDBError("删除预算失败", err)
	}
	return nil
}

// CheckBudgetExist 检查预算是否已存在
func (s *BudgetService) CheckBudgetExist(userID, ledgerID uint64, budgetType, cycleType int8, year int, categoryID *uint64, month *int8) (bool, error) {
	var budget model.BizBudget
	dbHelper := utils.NewDBHelper(s.db)

	// 构造查询条件
	cond := "user_id = ? AND ledger_id = ? AND budget_type = ? AND cycle_type = ? AND year = ?"
	args := []interface{}{userID, ledgerID, budgetType, cycleType, year}

	if budgetType == 2 && categoryID != nil {
		cond += " AND category_id = ?"
		args = append(args, *categoryID)
	} else {
		cond += " AND category_id IS NULL"
	}

	if cycleType == 1 && month != nil {
		cond += " AND month = ?"
		args = append(args, *month)
	} else {
		cond += " AND month IS NULL"
	}

	exist, err := dbHelper.GetByCond(&budget, cond, args...)
	if err != nil {
		return exist, apperror.NewDBError("检查预算存在失败", err)
	}
	return exist, nil
}
