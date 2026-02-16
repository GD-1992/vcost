package handler

import (
	"errors"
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

// AccountHandler 账户处理器
type AccountHandler struct {
	*BaseHandler   // 继承基础Handler
	accountService *service.AccountService
}

// NewAccountHandler 创建账户处理器
func NewAccountHandler(db *gorm.DB) *AccountHandler {
	return &AccountHandler{
		BaseHandler:    NewBaseHandler(db),
		accountService: service.NewAccountService(db),
	}
}

// CreateAccount 创建账户
// @Summary 创建账户
// @Description 创建新的账户，支持设置初始余额和信用额度
// @Tags 账户模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body dto.AccountCreateReq true "账户创建信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "创建成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/account [post]
func (h *AccountHandler) CreateAccount(c *gin.Context) {
	var req dto.AccountCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查账户名称是否已存在
	exist, err := h.accountService.CheckAccountExist(userID, req.AccountName)
	if err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			utils.AppError(c, appErr)
		}
		return
	}
	if exist {
		utils.Fail(c, errno.BusinessError, "账户名称已存在")
		return
	}

	// 创建账户
	account := model.BizAccount{
		UserID:      userID,
		AccountName: req.AccountName,
		AccountType: req.AccountType,
		Currency:    req.Currency,
		Balance:     req.InitialBalance,
		CreditLimit: req.CreditLimit,
		Remark:      req.Remark,
		Sort:        req.Sort,
	}

	if err := h.accountService.CreateAccount(&account); err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			utils.AppError(c, appErr)
		}
		return
	}

	utils.Success(c, gin.H{
		"account_id":   account.ID,
		"account_name": account.AccountName,
		"balance":      account.Balance,
	})
}

// ListAccount 查询账户列表
// @Summary 查询账户列表
// @Description 查询用户的账户列表，返回账户详情和总余额
// @Tags 账户模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param type query int false "账户类型"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "查询成功"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/account [get]
func (h *AccountHandler) ListAccount(c *gin.Context) {
	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 查询参数
	accountType := utils.ParseInt(c.DefaultQuery("type", "0"))

	// 使用服务层查询账户列表
	accounts, totalBalance, err := h.accountService.ListAccount(userID, accountType)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}

	utils.Success(c, gin.H{
		"accounts":      accounts,
		"total_balance": totalBalance,
	})
}

// UpdateAccount 更新账户
// @Summary 更新账户
// @Description 修改账户名称、类型、备注等信息
// @Tags 账户模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "账户ID"
// @Param req body dto.AccountUpdateReq true "更新信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "更新成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "账户不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/account/{id} [put]
func (h *AccountHandler) UpdateAccount(c *gin.Context) {
	// 获取账户ID
	accountID := utils.ParseUint64(c.Param("id"))
	if accountID == 0 {
		utils.Fail(c, errno.ParamError, "无效的账户ID")
		return
	}

	var req dto.AccountUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查账户是否存在且属于当前用户
	account, err := h.accountService.GetAccountByID(accountID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if account == nil {
		utils.Fail(c, errno.BusinessError, "账户不存在")
		return
	}

	// 检查账户名称是否已存在（排除当前账户）
	if req.AccountName != "" && req.AccountName != account.AccountName {
		existing, err := h.accountService.CheckAccountExistExclude(userID, req.AccountName, accountID)
		if err != nil {
			if appErr, ok := err.(*apperror.AppError); ok {
				utils.AppError(c, appErr)
			} else {
				utils.DBError(c, err)
			}
			return
		}
		if existing {
			utils.Fail(c, errno.BusinessError, "账户名称已存在")
			return
		}
	}

	// 检查是否修改账户类型（如果账户有账单，禁止修改）
	if req.AccountType > 0 && req.AccountType != account.AccountType {
		hasBill, err := h.accountService.HasBill(accountID)
		if err != nil {
			if appErr, ok := err.(*apperror.AppError); ok {
				utils.AppError(c, appErr)
			} else {
				utils.DBError(c, err)
			}
			return
		}
		if hasBill {
			utils.Fail(c, errno.BusinessError, "账户已有交易记录，无法修改账户类型")
			return
		}
	}

	// 构建更新数据
	updateData := make(map[string]interface{})
	if req.AccountName != "" {
		updateData["account_name"] = req.AccountName
	}
	if req.AccountType > 0 {
		updateData["account_type"] = req.AccountType
	}
	if req.Currency != "" {
		updateData["currency"] = req.Currency
	}
	if req.Remark != "" {
		updateData["remark"] = req.Remark
	}
	if req.Sort > 0 {
		updateData["sort"] = req.Sort
	}

	// 执行更新
	if len(updateData) > 0 {
		if err := h.accountService.UpdateAccount(accountID, updateData); err != nil {
			if appErr, ok := err.(*apperror.AppError); ok {
				utils.AppError(c, appErr)
			} else {
				utils.DBError(c, err)
			}
			return
		}
	}

	utils.Success(c, gin.H{"msg": "账户更新成功"})
}

// DeleteAccount 删除账户
// @Summary 删除账户
// @Description 软删除账户，余额为0且无交易记录的账户可删除
// @Tags 账户模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "账户ID"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "删除成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "账户不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/account/{id} [delete]
func (h *AccountHandler) DeleteAccount(c *gin.Context) {
	// 获取账户ID
	accountID := utils.ParseUint64(c.Param("id"))
	if accountID == 0 {
		utils.Fail(c, errno.ParamError, "无效的账户ID")
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查账户是否存在且属于当前用户
	account, err := h.accountService.GetAccountByID(accountID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if account == nil {
		utils.Fail(c, errno.BusinessError, "账户不存在")
		return
	}

	// 检查账户余额是否为0
	if account.Balance != 0 {
		utils.Fail(c, errno.BusinessError, "账户余额不为0，无法删除")
		return
	}

	// 检查账户是否有相关的账单
	hasBill, err := h.accountService.HasBill(accountID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if hasBill {
		utils.Fail(c, errno.BusinessError, "账户有交易记录，无法删除")
		return
	}

	// 软删除账户
	if err := h.accountService.DeleteAccount(accountID); err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}

	utils.Success(c, gin.H{"msg": "账户删除成功"})
}
