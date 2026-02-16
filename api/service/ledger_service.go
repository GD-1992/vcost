package service

import (
	"vcost/model"
	"vcost/utils"

	"gorm.io/gorm"
)

// LedgerService 账本服务
type LedgerService struct {
	db *gorm.DB
}

// NewLedgerService 创建账本服务
func NewLedgerService(db *gorm.DB) *LedgerService {
	return &LedgerService{db: db}
}

// CreateLedger 创建账本
func (s *LedgerService) CreateLedger(ledger *model.BizLedger) error {
	dbHelper := utils.NewDBHelper(s.db)
	return dbHelper.Create(ledger)
}

// GetLedgerByID 根据ID获取账本信息
func (s *LedgerService) GetLedgerByID(ledgerID uint64) (*model.BizLedger, error) {
	var ledger model.BizLedger
	dbHelper := utils.NewDBHelper(s.db)
	exist, err := dbHelper.GetByID(&ledger, ledgerID)
	if err != nil {
		return nil, err
	}
	if !exist {
		return nil, nil
	}
	return &ledger, nil
}

// ListLedger 获取用户的账本列表
func (s *LedgerService) ListLedger(userID uint64) ([]model.BizLedger, error) {
	var ledgers []model.BizLedger
	dbHelper := utils.NewDBHelper(s.db)
	err := dbHelper.GetAllByCond(&ledgers, "owner_id = ?", userID)
	return ledgers, err
}

// UpdateLedger 更新账本信息
func (s *LedgerService) UpdateLedger(ledgerID uint64, data map[string]interface{}) error {
	dbHelper := utils.NewDBHelper(s.db)
	return dbHelper.UpdateByID(&model.BizLedger{}, ledgerID, data)
}

// DeleteLedger 删除账本
func (s *LedgerService) DeleteLedger(ledgerID uint64) error {
	dbHelper := utils.NewDBHelper(s.db)
	return dbHelper.SoftDelete(&model.BizLedger{}, ledgerID)
}

// ShareLedger 共享账本
func (s *LedgerService) ShareLedger(share *model.BizLedgerShare) error {
	dbHelper := utils.NewDBHelper(s.db)
	return dbHelper.Create(share)
}

// CancelShare 取消共享
func (s *LedgerService) CancelShare(shareID uint64) error {
	dbHelper := utils.NewDBHelper(s.db)
	return dbHelper.SoftDelete(&model.BizLedgerShare{}, shareID)
}
