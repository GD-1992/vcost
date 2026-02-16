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

// BillHandler 账单处理器
type BillHandler struct {
	*BaseHandler                      // 继承基础Handler
	billService  *service.BillService // 账单服务
}

// NewBillHandler 创建账单处理器
func NewBillHandler(db *gorm.DB) *BillHandler {
	return &BillHandler{
		BaseHandler: NewBaseHandler(db),
		billService: service.NewBillService(db),
	}
}

// CreateBill 创建账单
// @Summary 创建账单
// @Description 创建收支或转账账单，支持校验账本、分类、账户权限，更新账户余额
// @Tags 账单模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body dto.BillCreateReq true "账单信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "创建成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/bill [post]
func (h *BillHandler) CreateBill(c *gin.Context) {
	var req dto.BillCreateReq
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

	// 4. 支出场景校验余额
	if req.BillType == 2 && account.Balance < req.Amount {
		utils.Fail(c, errno.BalanceNotEnough)
		return
	}

	// 5. 使用服务层创建账单
	bill := model.BizBill{
		UserID:          userID,
		LedgerID:        req.LedgerID,
		BillType:        req.BillType,
		CategoryID:      req.CategoryID,
		AccountID:       req.AccountID,
		TargetAccountID: req.TargetAccountID,
		Amount:          req.Amount,
		Currency:        req.Currency,
		BillTime:        req.BillTime,
		Remark:          req.Remark,
		BillImg:         req.BillImg,
	}

	err = h.billService.CreateBill(&bill)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "创建账单失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"bill_id": bill.ID})
}

// QueryBill 分页查询账单
// @Summary 分页查询账单
// @Description 按账本、类型、时间、分类等条件分页查询账单，关联返回分类、账户名称
// @Tags 账单模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body dto.BillQueryReq true "查询条件"
// @Success 200 {object} dto.Response{data=dto.PageResp{list=[]model.BizBill}} "查询成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/bill/query [post]
func (h *BillHandler) QueryBill(c *gin.Context) {
	var req dto.BillQueryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 使用服务层查询账单
	bills, total, err := h.billService.QueryBill(
		userID,
		req.LedgerID,
		req.BillType,
		req.CategoryID,
		req.AccountID,
		req.StartTime,
		req.EndTime,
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
		List:     bills,
	})
}

// GetBillDetail 获取账单详情
// @Summary 获取账单详情
// @Description 根据账单ID获取账单详细信息，包含标签、关联分类、账户名称
// @Tags 账单模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "账单ID"
// @Success 200 {object} dto.Response{data=model.BizBill} "获取成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "账单不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/bill/{id} [get]
func (h *BillHandler) GetBillDetail(c *gin.Context) {
	// 获取账单ID
	billID := utils.ParseUint64(c.Param("id"))
	if billID == 0 {
		utils.Fail(c, errno.ParamError, "无效的账单ID")
		return
	}

	// 检查账单权限
	ok, err, bill := utils.CheckBillPermission(c, h.db, billID)
	if !ok {
		if err != nil {
			utils.DBError(c, err)
		}
		return
	}

	utils.Success(c, bill)
}

// UpdateBill 更新账单
// @Summary 更新账单
// @Description 修改账单金额、分类、时间等，同步更新账户余额
// @Tags 账单模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "账单ID"
// @Param req body dto.BillUpdateReq true "更新信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "更新成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "账单不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/bill/{id} [put]
func (h *BillHandler) UpdateBill(c *gin.Context) {
	// 获取账单ID
	billID := utils.ParseUint64(c.Param("id"))
	if billID == 0 {
		utils.Fail(c, errno.ParamError, "无效的账单ID")
		return
	}

	var req dto.BillUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查账单权限
	ok, err, _ := utils.CheckBillPermission(c, h.db, billID)
	if !ok {
		if err != nil {
			utils.DBError(c, err)
		}
		return
	}

	// 2. 构造更新数据（
	updateData := make(map[string]interface{})
	if req.CategoryID != nil && *req.CategoryID > 0 {
		// 校验新分类是否存在
		var category model.BizCategory
		catExist, err := h.dbHelper.GetByCond(&category, "id = ? AND user_id = ?", *req.CategoryID, userID)
		if err != nil {
			utils.DBError(c, err)
			return
		}
		if !catExist {
			utils.Fail(c, errno.CategoryNotFound)
			return
		}
		updateData["category_id"] = *req.CategoryID
	}
	if req.Amount > 0 {
		updateData["amount"] = req.Amount
	}
	if req.BillTime != "" {
		updateData["bill_time"] = req.BillTime
	}
	if req.Remark != "" {
		updateData["remark"] = req.Remark
	}
	if req.BillImg != "" {
		updateData["bill_img"] = req.BillImg
	}
	if req.TargetAccountID != nil && *req.TargetAccountID > 0 {
		// 校验目标账户是否存在
		var account model.BizAccount
		accExist, err := h.dbHelper.GetByCond(&account, "id = ? AND user_id = ?", *req.TargetAccountID, userID)
		if err != nil {
			utils.DBError(c, err)
			return
		}
		if !accExist {
			utils.Fail(c, errno.AccountNotFound)
			return
		}
		updateData["target_account_id"] = *req.TargetAccountID
	}

	// 没有需要更新的字段
	if len(updateData) == 0 {
		utils.Fail(c, errno.ParamError, "请提供需要更新的字段")
		return
	}

	// 3. 使用服务层更新账单
	err = h.billService.UpdateBill(billID, updateData)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "更新账单失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"msg": "更新成功"})
}

// DeleteBill 删除账单
// @Summary 删除账单
// @Description 软删除账单，同步回滚账户余额
// @Tags 账单模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "账单ID"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "删除成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "账单不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/bill/{id} [delete]
func (h *BillHandler) DeleteBill(c *gin.Context) {
	// 获取账单ID
	billID := utils.ParseUint64(c.Param("id"))
	if billID == 0 {
		utils.Fail(c, errno.ParamError, "无效的账单ID")
		return
	}

	// 检查账单权限
	ok, err, _ := utils.CheckBillPermission(c, h.db, billID)
	if !ok {
		if err != nil {
			utils.DBError(c, err)
		}
		return
	}

	// 2. 使用服务层删除账单
	err = h.billService.DeleteBill(billID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "删除账单失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"msg": "删除成功"})
}
