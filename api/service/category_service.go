package service

import (
	"vcost/apperror"
	"vcost/model"
	"vcost/utils"

	"gorm.io/gorm"
)

// CategoryService 分类服务
type CategoryService struct {
	db *gorm.DB
}

// NewCategoryService 创建分类服务
func NewCategoryService(db *gorm.DB) *CategoryService {
	return &CategoryService{db: db}
}

// CreateCategory 创建分类
func (s *CategoryService) CreateCategory(category *model.BizCategory) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.Create(category); err != nil {
		return apperror.NewDBError("创建分类失败", err)
	}
	return nil
}

// GetCategoryByID 根据ID获取分类信息
func (s *CategoryService) GetCategoryByID(categoryID uint64) (*model.BizCategory, error) {
	var category model.BizCategory
	dbHelper := utils.NewDBHelper(s.db)
	exist, err := dbHelper.GetByID(&category, categoryID)
	if err != nil {
		return nil, apperror.NewDBError("获取分类失败", err)
	}
	if !exist {
		return nil, nil
	}
	return &category, nil
}

// ListCategory 获取分类列表
func (s *CategoryService) ListCategory(userID uint64, categoryType int8, ledgerID *uint64) ([]model.BizCategory, error) {
	var categories []model.BizCategory
	dbHelper := utils.NewDBHelper(s.db)

	cond := "user_id = ?"
	args := []interface{}{userID}

	if categoryType > 0 {
		cond += " AND category_type = ?"
		args = append(args, categoryType)
	}

	if ledgerID != nil {
		// 同时获取全局分类和指定账本的分类
		var globalCategories []model.BizCategory
		err := dbHelper.GetAllByCond(&globalCategories, "user_id = ? AND ledger_id IS NULL", userID)
		if err != nil {
			return nil, apperror.NewDBError("获取分类失败", err)
		}

		var ledgerCategories []model.BizCategory
		err = dbHelper.GetAllByCond(&ledgerCategories, "user_id = ? AND ledger_id = ?", userID, *ledgerID)
		if err != nil {
			return nil, apperror.NewDBError("获取分类失败", err)
		}

		// 合并结果
		categories = append(globalCategories, ledgerCategories...)
		return categories, nil
	}

	err := dbHelper.GetAllByCond(&categories, cond, args...)
	if err != nil {
		return categories, apperror.NewDBError("获取分类列表失败", err)
	}
	return categories, nil
}

// UpdateCategory 更新分类
func (s *CategoryService) UpdateCategory(categoryID uint64, data map[string]interface{}) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.UpdateByID(&model.BizCategory{}, categoryID, data); err != nil {
		return apperror.NewDBError("更新分类失败", err)
	}
	return nil
}

// DeleteCategory 删除分类
func (s *CategoryService) DeleteCategory(categoryID uint64) error {
	dbHelper := utils.NewDBHelper(s.db)
	if err := dbHelper.SoftDelete(&model.BizCategory{}, categoryID); err != nil {
		return apperror.NewDBError("删除分类失败", err)
	}
	return nil
}

// HasBill 检查分类是否有交易记录
func (s *CategoryService) HasBill(categoryID uint64) (bool, error) {
	var count int64
	if err := s.db.Model(&model.BizBill{}).Where("category_id = ? AND deleted = 0", categoryID).Count(&count).Error; err != nil {
		return false, apperror.NewDBError("检查分类交易记录失败", err)
	}
	return count > 0, nil
}
