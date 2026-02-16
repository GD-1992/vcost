package service

import (
	"vcost/model"
	"vcost/utils"

	"gorm.io/gorm"
)

// TagService 标签服务
type TagService struct {
	db *gorm.DB
}

// NewTagService 创建标签服务
func NewTagService(db *gorm.DB) *TagService {
	return &TagService{db: db}
}

// CreateTag 创建标签
func (s *TagService) CreateTag(tag *model.BizTag) error {
	dbHelper := utils.NewDBHelper(s.db)
	return dbHelper.Create(tag)
}

// GetTagByID 根据ID获取标签信息
func (s *TagService) GetTagByID(tagID uint64) (*model.BizTag, error) {
	var tag model.BizTag
	dbHelper := utils.NewDBHelper(s.db)
	exist, err := dbHelper.GetByID(&tag, tagID)
	if err != nil {
		return nil, err
	}
	if !exist {
		return nil, nil
	}
	return &tag, nil
}

// ListTag 获取标签列表
func (s *TagService) ListTag(userID uint64, ledgerID *uint64) ([]model.BizTag, error) {
	var tags []model.BizTag

	query := s.db.Where("user_id = ? AND deleted = ?", userID, 0)
	if ledgerID != nil {
		// 获取指定账本的标签和全局标签
		query = query.Where("ledger_id = ? OR ledger_id IS NULL", *ledgerID)
	} else {
		// 获取所有标签（包括全局标签）
		query = query
	}

	err := query.Order("create_time DESC").Find(&tags).Error
	return tags, err
}

// UpdateTag 更新标签
func (s *TagService) UpdateTag(tagID uint64, data map[string]interface{}) error {
	dbHelper := utils.NewDBHelper(s.db)
	return dbHelper.UpdateByID(&model.BizTag{}, tagID, data)
}

// DeleteTag 删除标签
func (s *TagService) DeleteTag(tagID uint64) error {
	dbHelper := utils.NewDBHelper(s.db)

	// 事务处理：删除标签与账单的关联，然后删除标签
	return dbHelper.Transaction(func(tx *gorm.DB) error {
		// 删除标签与账单的关联
		if err := tx.Where("tag_id = ?", tagID).Delete(&model.BizBillTag{}).Error; err != nil {
			return err
		}

		// 删除标签
		return tx.Delete(&model.BizTag{}, tagID).Error
	})
}
