package handler

import (
	"vcost/api/dto"
	"vcost/api/service"
	"vcost/apperror"
	"vcost/errno"
	"vcost/middleware"
	"vcost/model"
	"vcost/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// BudgetHandler 预算处理器
type BudgetHandler struct {
	*BaseHandler                         // 继承基础Handler
	budgetService *service.BudgetService // 预算服务
}

// NewBudgetHandler 创建预算处理器
func NewBudgetHandler(db *gorm.DB) *BudgetHandler {
	return &BudgetHandler{
		BaseHandler:   NewBaseHandler(db),
		budgetService: service.NewBudgetService(db),
	}
}

// CreateBudget 创建预算
// @Summary 创建预算
// @Description 创建月度或年度预算，支持全局预算和分类预算
// @Tags 预算模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body dto.BudgetCreateReq true "预算创建信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "创建成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/budget [post]
func (h *BudgetHandler) CreateBudget(c *gin.Context) {
	var req dto.BudgetCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 1. 校验账本是否存在且有权限
	if ok, err := utils.CheckLedgerPermission(c, h.db, req.LedgerID); !ok {
		if err != nil {
			utils.DBError(c, err)
		}
		return
	}

	// 2. 校验分类是否存在（如果是分类预算）
	if req.BudgetType == 2 && req.CategoryID != nil {
		var category model.BizCategory
		exist, err := h.dbHelper.GetByCond(&category, "id = ? AND user_id = ?", *req.CategoryID, userID)
		if err != nil {
			utils.DBError(c, err)
			return
		}
		if !exist {
			utils.Fail(c, errno.CategoryNotFound)
			return
		}
	}

	// 3. 校验月度预算是否提供月份
	if req.CycleType == 1 && req.Month == nil {
		utils.Fail(c, errno.ParamError, "月度预算必须提供月份")
		return
	}

	// 4. 检查预算是否已存在
	exist, err := h.budgetService.CheckBudgetExist(userID, req.LedgerID, req.BudgetType, req.CycleType, req.Year, req.CategoryID, req.Month)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if exist {
		utils.Fail(c, errno.BusinessError, "预算已存在")
		return
	}

	// 5. 创建预算
	budget := model.BizBudget{
		UserID:       userID,
		LedgerID:     req.LedgerID,
		BudgetType:   req.BudgetType,
		CategoryID:   req.CategoryID,
		CycleType:    req.CycleType,
		BudgetAmount: req.BudgetAmount,
		Year:         req.Year,
		Month:        req.Month,
		UsedAmount:   0,
	}

	err = h.budgetService.CreateBudget(&budget)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "创建预算失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"budget_id": budget.ID})
}

// QueryBudget 查询预算列表
// @Summary 查询预算列表
// @Description 查询用户的预算列表，支持分页和多条件筛选
// @Tags 预算模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param ledger_id query int false "账本ID"
// @Param budget_type query int false "预算类型：1全局，2分类"
// @Param cycle_type query int false "周期类型：1月度，2年度"
// @Param year query int false "年份"
// @Param month query int false "月份"
// @Param page query int false "页码，默认1"
// @Param page_size query int false "每页大小，默认10"
// @Success 200 {object} dto.Response{data=dto.PageResp{list=[]model.BizBudget}} "查询成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/budget [get]
func (h *BudgetHandler) QueryBudget(c *gin.Context) {
	var req dto.BudgetQueryReq
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 使用服务层查询预算
	budgets, total, err := h.budgetService.QueryBudget(
		userID,
		req.LedgerID,
		req.BudgetType,
		req.CycleType,
		req.Year,
		req.Month,
		req.Page,
		req.PageSize,
	)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}

	// 构造响应数据
	utils.Success(c, dto.PageResp{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		List:     budgets,
	})
}

// UpdateBudget 更新预算
// @Summary 更新预算
// @Description 修改预算金额
// @Tags 预算模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "预算ID"
// @Param req body dto.BudgetUpdateReq true "更新信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "更新成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "预算不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/budget/{id} [put]
func (h *BudgetHandler) UpdateBudget(c *gin.Context) {
	// 获取预算ID
	budgetID := utils.ParseUint64(c.Param("id"))
	if budgetID == 0 {
		utils.Fail(c, errno.ParamError, "无效的预算ID")
		return
	}

	var req dto.BudgetUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查预算是否存在且属于当前用户
	var budget model.BizBudget
	exist, err := h.dbHelper.GetByCond(&budget, "id = ? AND user_id = ?", budgetID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.BudgetNotFound)
		return
	}

	// 更新预算金额
	updateData := map[string]interface{}{
		"budget_amount": req.BudgetAmount,
	}

	err = h.budgetService.UpdateBudget(budgetID, updateData)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "更新预算失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"msg": "更新成功"})
}

// DeleteBudget 删除预算
// @Summary 删除预算
// @Description 删除预算记录
// @Tags 预算模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "预算ID"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "删除成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "预算不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/budget/{id} [delete]
func (h *BudgetHandler) DeleteBudget(c *gin.Context) {
	// 获取预算ID
	budgetID := utils.ParseUint64(c.Param("id"))
	if budgetID == 0 {
		utils.Fail(c, errno.ParamError, "无效的预算ID")
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查预算是否存在且属于当前用户
	var budget model.BizBudget
	exist, err := h.dbHelper.GetByCond(&budget, "id = ? AND user_id = ?", budgetID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.BudgetNotFound)
		return
	}

	// 删除预算
	err = h.budgetService.DeleteBudget(budgetID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "删除预算失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"msg": "删除成功"})
}
