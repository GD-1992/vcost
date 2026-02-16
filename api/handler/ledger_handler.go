package handler

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"vcost/api/dto"
	"vcost/api/service"
	"vcost/apperror"
	"vcost/errno"
	"vcost/middleware"
	"vcost/model"
	"vcost/utils"
)

// LedgerHandler 账本处理器
type LedgerHandler struct {
	*BaseHandler  // 继承基础Handler
	ledgerService *service.LedgerService
}

// NewLedgerHandler 创建账本处理器
func NewLedgerHandler(db *gorm.DB) *LedgerHandler {
	return &LedgerHandler{
		BaseHandler:   NewBaseHandler(db),
		ledgerService: service.NewLedgerService(db),
	}
}

// CreateLedger 创建账本
// @Summary 创建账本
// @Description 创建新的账本，支持设置默认账本和货币类型
// @Tags 账本模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body dto.LedgerCreateReq true "账本创建信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "创建成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/ledger [post]
func (h *LedgerHandler) CreateLedger(c *gin.Context) {
	var req dto.LedgerCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查账本数量限制（免费用户限制）
	var ledgerCount int64
	if err := h.db.Model(&model.BizLedger{}).Where("owner_id = ? AND deleted = 0", userID).Count(&ledgerCount).Error; err != nil {
		utils.DBError(c, err)
		return
	}

	// 这里可以添加会员权限检查，例如免费用户最多创建3个账本
	// if ledgerCount >= 3 {
	// 	utils.Fail(c, errno.PermissionErr, "账本数量达到上限，请升级会员")
	// 	return
	// }

	// 检查是否设置为默认账本，如果是，先将其他账本设为非默认
	if req.IsDefault == 1 {
		if err := h.db.Model(&model.BizLedger{}).Where("owner_id = ? AND is_default = 1", userID).Update("is_default", 0).Error; err != nil {
			utils.DBError(c, err)
			return
		}
	}

	// 创建账本
	ledger := model.BizLedger{
		LedgerName:    req.LedgerName,
		OwnerID:       userID,
		Description:   req.Description,
		Currency:      req.Currency,
		MonthStartDay: req.MonthStartDay,
		IsDefault:     req.IsDefault,
	}

	if err := h.ledgerService.CreateLedger(&ledger); err != nil {
		utils.DBError(c, err)
		return
	}

	utils.Success(c, gin.H{
		"ledger_id":   ledger.ID,
		"ledger_name": ledger.LedgerName,
	})
}

// ListLedger 分页查询账本列表
// @Summary 分页查询账本列表
// @Description 查询用户拥有的账本和共享的账本，支持分页
// @Tags 账本模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param page query int false "页码，默认1"
// @Param page_size query int false "每页大小，默认10"
// @Success 200 {object} dto.Response{data=dto.PageResp{list=[]model.BizLedger}} "查询成功"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/ledger [get]
func (h *LedgerHandler) ListLedger(c *gin.Context) {
	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 分页参数
	page := utils.ParseInt(c.DefaultQuery("page", "1"))
	pageSize := utils.ParseInt(c.DefaultQuery("page_size", "10"))

	// 查询本人创建的账本和共享的账本
	var ledgers []model.BizLedger
	var total int64

	// 构建查询条件：本人创建的账本 或 共享给本人的账本
	subQuery := h.db.Model(&model.BizLedgerShare{}).Select("ledger_id").Where("user_id = ? AND status = 1", userID)
	query := h.db.Model(&model.BizLedger{}).Where("(owner_id = ? OR id IN (?)) AND deleted = 0", userID, subQuery)

	// 查询总数
	if err := query.Count(&total).Error; err != nil {
		utils.DBError(c, err)
		return
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("is_default DESC, create_time DESC").Find(&ledgers).Error; err != nil {
		utils.DBError(c, err)
		return
	}

	utils.Success(c, dto.PageResp{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		List:     ledgers,
	})
}

// GetLedgerDetail 获取账本详情
// @Summary 获取账本详情
// @Description 根据账本ID获取账本详细信息
// @Tags 账本模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "账本ID"
// @Success 200 {object} dto.Response{data=model.BizLedger} "获取成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "账本不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/ledger/{id} [get]
func (h *LedgerHandler) GetLedgerDetail(c *gin.Context) {
	// 获取账本ID
	ledgerID := utils.ParseUint64(c.Param("id"))
	if ledgerID == 0 {
		utils.Fail(c, errno.ParamError, "无效的账本ID")
		return
	}

	// 检查账本权限
	ok, err := utils.CheckLedgerPermission(c, h.db, ledgerID)
	if !ok {
		if err != nil {
			utils.DBError(c, err)
		}
		return
	}

	// 查询账本详情
	var ledger model.BizLedger
	exist, err := h.dbHelper.GetByID(&ledger, ledgerID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.LedgerNotFound)
		return
	}

	// 这里可以添加账本统计逻辑，例如本月收支情况

	utils.Success(c, ledger)
}

// UpdateLedger 更新账本
// @Summary 更新账本
// @Description 修改账本名称、描述、货币类型等信息
// @Tags 账本模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "账本ID"
// @Param req body dto.LedgerUpdateReq true "更新信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "更新成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "账本不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/ledger/{id} [put]
func (h *LedgerHandler) UpdateLedger(c *gin.Context) {
	// 获取账本ID
	ledgerID := utils.ParseUint64(c.Param("id"))
	if ledgerID == 0 {
		utils.Fail(c, errno.ParamError, "无效的账本ID")
		return
	}

	var req dto.LedgerUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查账本是否存在且属于当前用户
	var ledger model.BizLedger
	exist, err := h.dbHelper.GetByCond(&ledger, "id = ? AND owner_id = ?", ledgerID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.LedgerNoPerm, "无权限修改该账本")
		return
	}

	// 构建更新数据
	updateData := make(map[string]interface{})
	if req.LedgerName != "" {
		updateData["ledger_name"] = req.LedgerName
	}
	if req.Description != "" {
		updateData["description"] = req.Description
	}
	if req.Currency != "" {
		updateData["currency"] = req.Currency
	}
	if req.MonthStartDay > 0 {
		updateData["month_start_day"] = req.MonthStartDay
	}

	// 处理默认账本设置
	if req.IsDefault == 1 {
		// 将其他账本设为非默认
		if err := h.db.Model(&model.BizLedger{}).Where("owner_id = ? AND id != ?", userID, ledgerID).Update("is_default", 0).Error; err != nil {
			utils.DBError(c, err)
			return
		}
		updateData["is_default"] = 1
	} else if req.IsDefault == 0 {
		updateData["is_default"] = 0
	}

	// 执行更新
	if len(updateData) > 0 {
		if err := h.dbHelper.UpdateByID(&model.BizLedger{}, ledgerID, updateData); err != nil {
			utils.DBError(c, err)
			return
		}
	}

	utils.Success(c, gin.H{"msg": "账本更新成功"})
}

// DeleteLedger 删除账本
// @Summary 删除账本
// @Description 软删除账本，仅账本所有者可操作
// @Tags 账本模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "账本ID"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "删除成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "账本不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/ledger/{id} [delete]
func (h *LedgerHandler) DeleteLedger(c *gin.Context) {
	// 获取账本ID
	ledgerID := utils.ParseUint64(c.Param("id"))
	if ledgerID == 0 {
		utils.Fail(c, errno.ParamError, "无效的账本ID")
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查账本是否存在且属于当前用户
	var ledger model.BizLedger
	exist, err := h.dbHelper.GetByCond(&ledger, "id = ? AND owner_id = ?", ledgerID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.LedgerNoPerm, "无权限删除该账本")
		return
	}

	// 检查账本下是否有账单
	var billCount int64
	if err := h.db.Model(&model.BizBill{}).Where("ledger_id = ? AND deleted = 0", ledgerID).Count(&billCount).Error; err != nil {
		utils.DBError(c, err)
		return
	}
	if billCount > 0 {
		utils.Fail(c, errno.BusinessError, "账本下存在账单，无法删除")
		return
	}

	// 软删除账本
	if err := h.dbHelper.SoftDelete(&model.BizLedger{}, ledgerID); err != nil {
		utils.DBError(c, err)
		return
	}

	// 删除相关的共享记录
	if err := h.db.Where("ledger_id = ?", ledgerID).Delete(&model.BizLedgerShare{}).Error; err != nil {
		utils.DBError(c, err)
		return
	}

	utils.Success(c, gin.H{"msg": "账本删除成功"})
}

// ShareLedger 共享账本
// @Summary 共享账本
// @Description 将账本共享给其他用户，设置权限
// @Tags 账本模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body dto.LedgerShareReq true "共享信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "共享成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "账本或用户不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/ledger/share [post]
func (h *LedgerHandler) ShareLedger(c *gin.Context) {
	var req dto.LedgerShareReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查账本是否存在且属于当前用户
	var ledger model.BizLedger
	exist, err := h.dbHelper.GetByCond(&ledger, "id = ? AND owner_id = ?", req.LedgerID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.LedgerNoPerm, "无权限共享该账本")
		return
	}

	// 检查被共享用户是否存在
	var targetUser model.SysUser
	targetExist, err := h.dbHelper.GetByID(&targetUser, req.UserID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !targetExist {
		utils.Fail(c, errno.UserNotFound, "被共享用户不存在")
		return
	}

	// 检查是否已经共享
	var existingShare model.BizLedgerShare
	existing, err := h.dbHelper.GetByCond(&existingShare, "ledger_id = ? AND user_id = ?", req.LedgerID, req.UserID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}

	if existing {
		// 更新现有共享记录
		updateData := map[string]interface{}{
			"permission": req.Permission,
			"status":     1,
		}
		if req.ExpireTime != nil {
			updateData["expire_time"] = req.ExpireTime
		}

		if err := h.dbHelper.UpdateByID(&model.BizLedgerShare{}, existingShare.ID, updateData); err != nil {
			utils.DBError(c, err)
			return
		}
	} else {
		// 创建新共享记录
		share := model.BizLedgerShare{
			LedgerID:   req.LedgerID,
			UserID:     req.UserID,
			Permission: req.Permission,
			Status:     1,
			ExpireTime: req.ExpireTime,
		}

		if err := h.dbHelper.Create(&share); err != nil {
			utils.DBError(c, err)
			return
		}
	}

	utils.Success(c, gin.H{"msg": "账本共享成功"})
}

// CancelShare 取消共享
// @Summary 取消共享
// @Description 取消账本共享，仅账本所有者可操作
// @Tags 账本模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "共享记录ID"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "取消成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "共享记录不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/ledger/share/{id} [delete]
func (h *LedgerHandler) CancelShare(c *gin.Context) {
	// 获取共享记录ID
	shareID := utils.ParseUint64(c.Param("id"))
	if shareID == 0 {
		utils.Fail(c, errno.ParamError, "无效的共享记录ID")
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查共享记录是否存在，且账本属于当前用户
	var share model.BizLedgerShare
	exist, err := h.dbHelper.GetByID(&share, shareID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.BusinessError, "共享记录不存在")
		return
	}

	// 检查账本所有权
	var ledger model.BizLedger
	ledgerExist, err := h.dbHelper.GetByCond(&ledger, "id = ? AND owner_id = ?", share.LedgerID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !ledgerExist {
		utils.Fail(c, errno.LedgerNoPerm, "无权限取消该共享")
		return
	}

	// 删除共享记录
	if err := h.dbHelper.SoftDelete(&model.BizLedgerShare{}, shareID); err != nil {
		utils.DBError(c, err)
		return
	}

	utils.Success(c, gin.H{"msg": "共享取消成功"})
}
