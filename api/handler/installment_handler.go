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

// InstallmentHandler 分期账单处理器
type InstallmentHandler struct {
	*BaseHandler                                   // 继承基础Handler
	installmentService *service.InstallmentService // 分期账单服务
}

// NewInstallmentHandler 创建分期账单处理器
func NewInstallmentHandler(db *gorm.DB) *InstallmentHandler {
	return &InstallmentHandler{
		BaseHandler:        NewBaseHandler(db),
		installmentService: service.NewInstallmentService(db),
	}
}

// CreateInstallment 创建分期账单
// @Summary 创建分期账单
// @Description 创建新的分期账单，支持设置总金额、期数和每期还款金额
// @Tags 分期账单模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body dto.InstallmentCreateReq true "分期账单创建信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "创建成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/installment [post]
func (h *InstallmentHandler) CreateInstallment(c *gin.Context) {
	var req dto.InstallmentCreateReq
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

	// 2. 校验还款账户是否存在
	var account model.BizAccount
	exist, err := h.dbHelper.GetByCond(&account, "id = ? AND user_id = ?", req.PayAccountID, userID)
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

	// 3. 创建分期账单
	installment := model.BizInstallment{
		UserID:          userID,
		LedgerID:        req.LedgerID,
		InstallmentName: req.InstallmentName,
		TotalAmount:     req.TotalAmount,
		TotalPeriod:     req.TotalPeriod,
		CurrentPeriod:   0,
		PeriodAmount:    req.PeriodAmount,
		StartTime:       req.StartTime,
		PayAccountID:    req.PayAccountID,
		Status:          1, // 初始状态为还款中
	}

	err = h.installmentService.CreateInstallment(&installment)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "创建分期账单失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"installment_id": installment.ID})
}

// QueryInstallment 查询分期账单列表
// @Summary 查询分期账单列表
// @Description 查询用户的分期账单列表，支持分页和筛选
// @Tags 分期账单模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param ledger_id query int false "账本ID"
// @Param status query int false "状态：1还款中，2已还清"
// @Param page query int false "页码，默认1"
// @Param page_size query int false "每页大小，默认10"
// @Success 200 {object} dto.Response{data=dto.PageResp{list=[]model.BizInstallment}} "查询成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/installment [get]
func (h *InstallmentHandler) QueryInstallment(c *gin.Context) {
	var req dto.InstallmentQueryReq
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 使用服务层查询分期账单
	installments, total, err := h.installmentService.QueryInstallment(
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
		List:     installments,
	})
}

// RepayInstallment 分期还款
// @Summary 分期还款
// @Description 偿还分期账单的一期款项
// @Tags 分期账单模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "分期账单ID"
// @Param req body dto.InstallmentRepayReq true "还款信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "还款成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "分期账单不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/installment/{id}/repay [post]
func (h *InstallmentHandler) RepayInstallment(c *gin.Context) {
	// 获取分期账单ID
	installmentID := utils.ParseUint64(c.Param("id"))
	if installmentID == 0 {
		utils.Fail(c, errno.ParamError, "无效的分期账单ID")
		return
	}

	var req dto.InstallmentRepayReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查分期账单是否存在且属于当前用户
	var installment model.BizInstallment
	exist, err := h.dbHelper.GetByCond(&installment, "id = ? AND user_id = ?", installmentID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.BusinessError, "分期账单不存在")
		return
	}

	// 检查分期账单状态
	if installment.Status != 1 {
		utils.Fail(c, errno.BusinessError, "分期账单状态不正确")
		return
	}

	// 检查是否已还清
	if installment.CurrentPeriod >= installment.TotalPeriod {
		utils.Fail(c, errno.BusinessError, "分期账单已还清")
		return
	}

	// 检查还款金额是否正确
	if req.Amount != installment.PeriodAmount {
		utils.Fail(c, errno.ParamError, "还款金额必须等于每期金额")
		return
	}

	// 检查还款账户余额
	var account model.BizAccount
	exist, err = h.dbHelper.GetByCond(&account, "id = ?", installment.PayAccountID)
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
	if account.Balance < req.Amount {
		utils.Fail(c, errno.BalanceNotEnough)
		return
	}

	// 使用服务层处理还款
	err = h.installmentService.RepayInstallment(installmentID, req.Amount)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "还款失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"msg": "还款成功"})
}
