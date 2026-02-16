package utils

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"vcost/errno"
	"vcost/middleware"
	"vcost/model"
)

// CheckLedgerPermission 检查用户对账本的权限
// c: Gin上下文
// db: 数据库连接
// ledgerID: 账本ID
// 返回值: 是否有权限，错误信息
func CheckLedgerPermission(c *gin.Context, db *gorm.DB, ledgerID uint64) (bool, error) {
	userID := middleware.GetUserID(c)

	// 1. 检查账本是否存在（考虑软删除）
	var count int64
	if err := db.Model(&model.BizLedger{}).Where("id = ? AND deleted = 0", ledgerID).Count(&count).Error; err != nil {
		return false, err
	}
	if count == 0 {
		Fail(c, errno.LedgerNotFound)
		return false, nil
	}

	// 2. 检查是否是账本所有者
	if err := db.Model(&model.BizLedger{}).Where("id = ? AND owner_id = ? AND deleted = 0", ledgerID, userID).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}

	// 3. 检查是否是共享用户
	if err := db.Model(&model.BizLedgerShare{}).Where("ledger_id = ? AND user_id = ? AND status = 1 AND deleted = 0", ledgerID, userID).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}

	// 4. 无权限
	Fail(c, errno.LedgerNoPerm)
	return false, nil
}

// CheckBillPermission 检查用户对账单的权限
// c: Gin上下文
// db: 数据库连接
// billID: 账单ID
// 返回值: 是否有权限，错误信息，账单信息
func CheckBillPermission(c *gin.Context, db *gorm.DB, billID uint64) (bool, error, model.BizBill) {
	userID := middleware.GetUserID(c)
	var bill model.BizBill

	// 检查账单是否存在且属于当前用户（考虑软删除）
	if err := db.Where("id = ? AND user_id = ? AND deleted = 0", billID, userID).First(&bill).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, errno.BillNotFound)
			return false, nil, bill
		}
		return false, err, bill
	}

	return true, nil, bill
}
