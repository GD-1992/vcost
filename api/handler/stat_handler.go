package handler

import (
	"vcost/api/dto"
	"vcost/api/service"
	"vcost/errno"
	"vcost/middleware"
	"vcost/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// StatHandler 统计处理器
type StatHandler struct {
	*BaseHandler                      // 继承基础Handler
	statService  *service.StatService // 统计服务
}

// NewStatHandler 创建统计处理器
func NewStatHandler(db *gorm.DB) *StatHandler {
	return &StatHandler{
		BaseHandler: NewBaseHandler(db),
		statService: service.NewStatService(db),
	}
}

// GetOverview 收支概览
// @Summary 收支概览
// @Description 获取用户的收支概览数据，包括今日、本周、本月、本年的收支情况
// @Tags 统计模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param ledger_id query int false "账本ID"
// @Success 200 {object} dto.Response{data=dto.StatOverviewResp} "查询成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/stat/overview [get]
func (h *StatHandler) GetOverview(c *gin.Context) {
	var req dto.StatOverviewReq
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 使用服务层获取概览数据
	data, err := h.statService.GetOverviewData(userID, req.LedgerID)
	if err != nil {
		utils.DBError(c, err)
		return
	}

	// 构造响应数据
	resp := dto.StatOverviewResp{
		TodayIncome:   data["todayIncome"],
		TodayExpense:  data["todayExpense"],
		WeekIncome:    data["weekIncome"],
		WeekExpense:   data["weekExpense"],
		MonthIncome:   data["monthIncome"],
		MonthExpense:  data["monthExpense"],
		YearIncome:    data["yearIncome"],
		YearExpense:   data["yearExpense"],
		TotalBalance:  data["totalBalance"],
		LedgerBalance: data["ledgerBalance"],
	}

	utils.Success(c, resp)
}

// GetCategoryStat 分类统计
// @Summary 分类统计
// @Description 按分类统计收支情况
// @Tags 统计模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param ledger_id query int false "账本ID"
// @Param bill_type query int true "账单类型：1收入，2支出"
// @Param start_time query string false "开始时间"
// @Param end_time query string false "结束时间"
// @Success 200 {object} dto.Response{data=dto.StatCategoryResp} "查询成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/stat/category [get]
func (h *StatHandler) GetCategoryStat(c *gin.Context) {
	var req dto.StatCategoryReq
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 校验账单类型
	if req.BillType != 1 && req.BillType != 2 {
		utils.Fail(c, errno.ParamError, "账单类型必须是1（收入）或2（支出）")
		return
	}

	// 使用服务层获取分类统计数据
	itemsData, totalAmount, err := h.statService.GetCategoryStat(userID, req.LedgerID, req.BillType, req.StartTime, req.EndTime)
	if err != nil {
		utils.DBError(c, err)
		return
	}

	// 构造响应数据
	items := make([]dto.CategoryStatItem, 0, len(itemsData))
	for _, item := range itemsData {
		items = append(items, dto.CategoryStatItem{
			CategoryID:   item["category_id"].(uint64),
			CategoryName: item["category_name"].(string),
			Amount:       item["amount"].(float64),
			Percentage:   item["percentage"].(float64),
		})
	}

	resp := dto.StatCategoryResp{
		TotalAmount: totalAmount,
		Items:       items,
	}

	utils.Success(c, resp)
}

// GetAccountStat 账户统计
// @Summary 账户统计
// @Description 统计各账户余额占比
// @Tags 统计模块
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} dto.Response{data=dto.StatAccountResp} "查询成功"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/stat/account [get]
func (h *StatHandler) GetAccountStat(c *gin.Context) {
	var req dto.StatAccountReq
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 使用服务层获取账户统计数据
	itemsData, totalBalance, err := h.statService.GetAccountStat(userID)
	if err != nil {
		utils.DBError(c, err)
		return
	}

	// 构造响应数据
	items := make([]dto.AccountStatItem, 0, len(itemsData))
	for _, item := range itemsData {
		items = append(items, dto.AccountStatItem{
			AccountID:   item["account_id"].(uint64),
			AccountName: item["account_name"].(string),
			Balance:     item["balance"].(float64),
			Percentage:  item["percentage"].(float64),
		})
	}

	resp := dto.StatAccountResp{
		TotalBalance: totalBalance,
		Items:        items,
	}

	utils.Success(c, resp)
}
