package service

import (
	"fmt"
	"time"
	"vcost/model"
	"vcost/utils"

	"gorm.io/gorm"
)

// StatService 统计服务
type StatService struct {
	db *gorm.DB
}

// NewStatService 创建统计服务
func NewStatService(db *gorm.DB) *StatService {
	return &StatService{db: db}
}

// GetOverviewData 获取收支概览数据
func (s *StatService) GetOverviewData(userID, ledgerID uint64) (map[string]float64, error) {
	// 计算时间范围
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	todayEnd := todayStart.Add(24 * time.Hour).Add(-time.Second)

	weekStart := todayStart.AddDate(0, 0, -int(todayStart.Weekday()))
	weekEnd := todayEnd

	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	monthEnd := todayEnd

	yearStart := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
	yearEnd := todayEnd

	// 构造查询条件
	baseCond := "user_id = ?"
	args := []interface{}{userID}

	if ledgerID > 0 {
		baseCond += " AND ledger_id = ?"
		args = append(args, ledgerID)
	}

	// 查询今日收支
	todayIncome, err := s.getBillAmount(baseCond+" AND bill_type = 1 AND bill_time BETWEEN ? AND ?", append(args, todayStart, todayEnd)...)
	if err != nil {
		return nil, err
	}
	todayExpense, err := s.getBillAmount(baseCond+" AND bill_type = 2 AND bill_time BETWEEN ? AND ?", append(args, todayStart, todayEnd)...)
	if err != nil {
		return nil, err
	}

	// 查询本周收支
	weekIncome, err := s.getBillAmount(baseCond+" AND bill_type = 1 AND bill_time BETWEEN ? AND ?", append(args, weekStart, weekEnd)...)
	if err != nil {
		return nil, err
	}
	weekExpense, err := s.getBillAmount(baseCond+" AND bill_type = 2 AND bill_time BETWEEN ? AND ?", append(args, weekStart, weekEnd)...)
	if err != nil {
		return nil, err
	}

	// 查询本月收支
	monthIncome, err := s.getBillAmount(baseCond+" AND bill_type = 1 AND bill_time BETWEEN ? AND ?", append(args, monthStart, monthEnd)...)
	if err != nil {
		return nil, err
	}
	monthExpense, err := s.getBillAmount(baseCond+" AND bill_type = 2 AND bill_time BETWEEN ? AND ?", append(args, monthStart, monthEnd)...)
	if err != nil {
		return nil, err
	}

	// 查询本年收支
	yearIncome, err := s.getBillAmount(baseCond+" AND bill_type = 1 AND bill_time BETWEEN ? AND ?", append(args, yearStart, yearEnd)...)
	if err != nil {
		return nil, err
	}
	yearExpense, err := s.getBillAmount(baseCond+" AND bill_type = 2 AND bill_time BETWEEN ? AND ?", append(args, yearStart, yearEnd)...)
	if err != nil {
		return nil, err
	}

	// 查询账户总余额
	totalBalance, err := s.getAccountBalance("user_id = ?", userID)
	if err != nil {
		return nil, err
	}

	// 查询账本总余额
	ledgerBalance := totalBalance
	if ledgerID > 0 {
		// 这里需要根据账本ID查询关联的账户余额，暂时简化处理
		ledgerBalance, err = s.getAccountBalance("user_id = ?", userID)
		if err != nil {
			return nil, err
		}
	}

	return map[string]float64{
		"todayIncome":   todayIncome,
		"todayExpense":  todayExpense,
		"weekIncome":    weekIncome,
		"weekExpense":   weekExpense,
		"monthIncome":   monthIncome,
		"monthExpense":  monthExpense,
		"yearIncome":    yearIncome,
		"yearExpense":   yearExpense,
		"totalBalance":  totalBalance,
		"ledgerBalance": ledgerBalance,
	}, nil
}

// GetCategoryStat 获取分类统计
func (s *StatService) GetCategoryStat(userID, ledgerID uint64, billType int8, startTime, endTime string) ([]map[string]interface{}, float64, error) {
	// 构造查询条件
	cond := "b.user_id = ? AND b.bill_type = ?"
	args := []interface{}{userID, billType}

	if ledgerID > 0 {
		cond += " AND b.ledger_id = ?"
		args = append(args, ledgerID)
	}

	if startTime != "" && endTime != "" {
		cond += " AND b.bill_time BETWEEN ? AND ?"
		args = append(args, startTime, endTime)
	}

	// 查询分类统计
	type CategoryStat struct {
		CategoryID   uint64  `json:"category_id"`
		CategoryName string  `json:"category_name"`
		Amount       float64 `json:"amount"`
	}

	var stats []CategoryStat
	query := fmt.Sprintf(`
		SELECT c.id as category_id, c.category_name, SUM(b.amount) as amount
		FROM biz_bill b
		JOIN biz_category c ON b.category_id = c.id
		WHERE %s
		GROUP BY c.id, c.category_name
		ORDER BY amount DESC
	`, cond)

	err := s.db.Raw(query, args...).Scan(&stats).Error
	if err != nil {
		return nil, 0, err
	}

	// 计算总金额
	totalAmount := 0.0
	for _, stat := range stats {
		totalAmount += stat.Amount
	}

	// 构造响应数据
	items := make([]map[string]interface{}, 0, len(stats))
	for _, stat := range stats {
		percentage := 0.0
		if totalAmount > 0 {
			percentage = (stat.Amount / totalAmount) * 100
		}

		items = append(items, map[string]interface{}{
			"category_id":   stat.CategoryID,
			"category_name": stat.CategoryName,
			"amount":        stat.Amount,
			"percentage":    percentage,
		})
	}

	return items, totalAmount, nil
}

// GetAccountStat 获取账户统计
func (s *StatService) GetAccountStat(userID uint64) ([]map[string]interface{}, float64, error) {
	// 查询账户余额
	var accounts []model.BizAccount
	dbHelper := utils.NewDBHelper(s.db)
	err := dbHelper.GetAllByCond(&accounts, "user_id = ?", userID)
	if err != nil {
		return nil, 0, err
	}

	// 计算总余额
	totalBalance := 0.0
	for _, account := range accounts {
		totalBalance += account.Balance
	}

	// 构造响应数据
	items := make([]map[string]interface{}, 0, len(accounts))
	for _, account := range accounts {
		percentage := 0.0
		if totalBalance > 0 {
			percentage = (account.Balance / totalBalance) * 100
		}

		items = append(items, map[string]interface{}{
			"account_id":   account.ID,
			"account_name": account.AccountName,
			"balance":      account.Balance,
			"percentage":   percentage,
		})
	}

	return items, totalBalance, nil
}

// getBillAmount 获取账单金额总和
func (s *StatService) getBillAmount(cond string, args ...interface{}) (float64, error) {
	var amount float64
	err := s.db.Model(&model.BizBill{}).Select("COALESCE(SUM(amount), 0)").Where(cond, args...).Scan(&amount).Error
	if err != nil {
		return 0, err
	}
	return amount, nil
}

// getAccountBalance 获取账户余额总和
func (s *StatService) getAccountBalance(cond string, args ...interface{}) (float64, error) {
	var balance float64
	err := s.db.Model(&model.BizAccount{}).Select("COALESCE(SUM(balance), 0)").Where(cond, args...).Scan(&balance).Error
	if err != nil {
		return 0, err
	}
	return balance, nil
}
