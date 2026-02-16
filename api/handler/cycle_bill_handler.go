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

// CycleBillHandler 周期账单处理器
type CycleBillHandler struct {
	*BaseHandler                               // 继承基础Handler
	cycleBillService *service.CycleBillService // 周期账单服务
}

// NewCycleBillHandler 创建周期账单处理器
func NewCycleBillHandler(db *gorm.DB) *CycleBillHandler {
	return &CycleBillHandler{
		BaseHandler:      NewBaseHandler(db),
		cycleBillService: service.NewCycleBillService(db),
	}
}

// CreateCycleBill 创建周期账单
// @Summary 创建周期账单
// @Description 创建周期性自动执行的账单，支持设置执行周期和规则
// @Tags 周期账单模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body dto.CycleBillCreateReq true "周期账单创建信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "创建成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/cycle-bill [post]
func (h *CycleBillHandler) CreateCycleBill(c *gin.Context) {
	var req dto.CycleBillCreateReq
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

	// 2. 校验分类是否存在
	var category model.BizCategory
	exist, err := h.dbHelper.GetByCond(&category, "id = ? AND user_id = ?", req.CategoryID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.CategoryNotFound)
		return
	}

	// 3. 校验账户是否存在
	var account model.BizAccount
	exist, err = h.dbHelper.GetByCond(&account, "id = ? AND user_id = ?", req.AccountID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.AccountNotFound)
		return
	}

	// 4. 校验目标账户是否存在（如果是转账）
	if req.BillType == 3 && req.TargetAccountID != nil {
		var targetAccount model.BizAccount
		exist, err := h.dbHelper.GetByCond(&targetAccount, "id = ? AND user_id = ?", *req.TargetAccountID, userID)
		if err != nil {
			utils.DBError(c, err)
			return
		}
		if !exist {
			utils.Fail(c, errno.AccountNotFound)
			return
		}
	}

	// 5. 创建周期账单
	cycleBill := model.BizCycleBill{
		UserID:          userID,
		LedgerID:        req.LedgerID,
		BillType:        req.BillType,
		CategoryID:      req.CategoryID,
		AccountID:       req.AccountID,
		TargetAccountID: req.TargetAccountID,
		Amount:          req.Amount,
		CycleType:       req.CycleType,
		CycleInterval:   req.CycleInterval,
		StartTime:       req.StartTime,
		EndTime:         req.EndTime,
		ExecuteDay:      req.ExecuteDay,
		Status:          1, // 初始状态为运行中
		Remark:          req.Remark,
	}

	err = h.cycleBillService.CreateCycleBill(&cycleBill)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "创建周期账单失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"cycle_bill_id": cycleBill.ID})
}

// QueryCycleBill 查询周期账单列表
// @Summary 查询周期账单列表
// @Description 查询用户的周期账单列表，支持分页和筛选
// @Tags 周期账单模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param ledger_id query int false "账本ID"
// @Param status query int false "状态：1运行中，2暂停，3结束"
// @Param page query int false "页码，默认1"
// @Param page_size query int false "每页大小，默认10"
// @Success 200 {object} dto.Response{data=dto.PageResp{list=[]model.BizCycleBill}} "查询成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/cycle-bill [get]
func (h *CycleBillHandler) QueryCycleBill(c *gin.Context) {
	var req dto.CycleBillQueryReq
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 使用服务层查询周期账单
	cycleBills, total, err := h.cycleBillService.QueryCycleBill(
		userID,
		req.LedgerID,
		req.Status,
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
		List:     cycleBills,
	})
}

// UpdateCycleBillStatus 更新周期账单状态（启停）
// @Summary 更新周期账单状态
// @Description 修改周期账单的运行状态，如暂停、恢复等
// @Tags 周期账单模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "周期账单ID"
// @Param req body dto.CycleBillUpdateReq true "状态更新信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "更新成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "周期账单不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/cycle-bill/{id} [put]
func (h *CycleBillHandler) UpdateCycleBillStatus(c *gin.Context) {
	// 获取周期账单ID
	cycleBillID := utils.ParseUint64(c.Param("id"))
	if cycleBillID == 0 {
		utils.Fail(c, errno.ParamError, "无效的周期账单ID")
		return
	}

	var req dto.CycleBillUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查周期账单是否存在且属于当前用户
	var cycleBill model.BizCycleBill
	exist, err := h.dbHelper.GetByCond(&cycleBill, "id = ? AND user_id = ?", cycleBillID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.BusinessError, "周期账单不存在")
		return
	}

	// 更新状态
	updateData := make(map[string]interface{})
	updateData["status"] = req.Status
	if req.Remark != "" {
		updateData["remark"] = req.Remark
	}

	err = h.cycleBillService.UpdateCycleBillStatus(cycleBillID, updateData)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "更新周期账单状态失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"msg": "更新成功"})
}

// DeleteCycleBill 删除周期账单
// @Summary 删除周期账单
// @Description 删除周期账单，停止自动执行
// @Tags 周期账单模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "周期账单ID"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "删除成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "周期账单不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/cycle-bill/{id} [delete]
func (h *CycleBillHandler) DeleteCycleBill(c *gin.Context) {
	// 获取周期账单ID
	cycleBillID := utils.ParseUint64(c.Param("id"))
	if cycleBillID == 0 {
		utils.Fail(c, errno.ParamError, "无效的周期账单ID")
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查周期账单是否存在且属于当前用户
	var cycleBill model.BizCycleBill
	exist, err := h.dbHelper.GetByCond(&cycleBill, "id = ? AND user_id = ?", cycleBillID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.BusinessError, "周期账单不存在")
		return
	}

	// 删除周期账单
	err = h.cycleBillService.DeleteCycleBill(cycleBillID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "删除周期账单失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"msg": "删除成功"})
}
