package handler

import (
	"vcost/api/dto"
	"vcost/apperror"
	"vcost/errno"
	"vcost/middleware"
	"vcost/model"
	"vcost/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TagHandler 标签处理器
type TagHandler struct {
	*BaseHandler // 继承基础Handler
}

// NewTagHandler 创建标签处理器
func NewTagHandler(db *gorm.DB) *TagHandler {
	return &TagHandler{
		BaseHandler: NewBaseHandler(db),
	}
}

// CreateTag 创建标签
// @Summary 创建标签
// @Description 创建新的标签，支持自定义颜色
// @Tags 标签模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body dto.TagCreateReq true "标签创建信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "创建成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/tag [post]
func (h *TagHandler) CreateTag(c *gin.Context) {
	var req dto.TagCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查标签名称是否已存在
	var existingTag model.BizTag
	var exist bool
	var err error
	if req.LedgerID != nil {
		exist, err = h.dbHelper.GetByCond(&existingTag, "user_id = ? AND ledger_id = ? AND tag_name = ?", userID, *req.LedgerID, req.Name)
	} else {
		exist, err = h.dbHelper.GetByCond(&existingTag, "user_id = ? AND ledger_id IS NULL AND tag_name = ?", userID, req.Name)
	}
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if exist {
		utils.Fail(c, errno.TagExists)
		return
	}

	// 创建标签
	tag := model.BizTag{
		UserID:   userID,
		LedgerID: req.LedgerID,
		TagName:  req.Name,
		Color:    req.Color,
	}

	err = h.dbHelper.Create(&tag)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "创建标签失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"tag_id": tag.ID})
}

// ListTag 查询标签列表
// @Summary 查询标签列表
// @Description 查询用户的所有标签
// @Tags 标签模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param ledger_id query integer false "账本ID（可选，为空时返回所有标签）"
// @Success 200 {object} dto.Response{data=[]model.BizTag} "查询成功"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/tag [get]
func (h *TagHandler) ListTag(c *gin.Context) {
	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 获取账本ID参数
	var ledgerID *uint64
	if ledgerIDStr := c.Query("ledger_id"); ledgerIDStr != "" {
		id := utils.ParseUint64(ledgerIDStr)
		if id > 0 {
			ledgerID = &id
		}
	}

	// 查询用户的标签列表
	var tags []model.BizTag
	query := h.db.Where("user_id = ? AND deleted = ?", userID, 0)
	if ledgerID != nil {
		// 获取指定账本的标签和全局标签
		query = query.Where("ledger_id = ? OR ledger_id IS NULL", *ledgerID)
	}
	err := query.Order("create_time DESC").Find(&tags).Error
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}

	// 构造响应数据
	utils.Success(c, tags)
}

// UpdateTag 更新标签
// @Summary 更新标签
// @Description 修改标签名称、颜色等信息
// @Tags 标签模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "标签ID"
// @Param req body dto.TagUpdateReq true "更新信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "更新成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "标签不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/tag/{id} [put]
func (h *TagHandler) UpdateTag(c *gin.Context) {
	// 获取标签ID
	tagID := utils.ParseUint64(c.Param("id"))
	if tagID == 0 {
		utils.Fail(c, errno.ParamError, "无效的标签ID")
		return
	}

	var req dto.TagUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查标签是否存在且属于当前用户
	var tag model.BizTag
	exist, err := h.dbHelper.GetByCond(&tag, "id = ? AND user_id = ?", tagID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.TagNotFound)
		return
	}

	// 检查新标签名称是否已存在（如果修改了名称）
	if req.Name != "" && req.Name != tag.TagName {
		var existingTag model.BizTag
		var exist bool
		var err error
		if tag.LedgerID != nil {
			exist, err = h.dbHelper.GetByCond(&existingTag, "user_id = ? AND ledger_id = ? AND tag_name = ? AND id != ?", userID, *tag.LedgerID, req.Name, tagID)
		} else {
			exist, err = h.dbHelper.GetByCond(&existingTag, "user_id = ? AND ledger_id IS NULL AND tag_name = ? AND id != ?", userID, req.Name, tagID)
		}
		if err != nil {
			utils.DBError(c, err)
			return
		}
		if exist {
			utils.Fail(c, errno.TagExists)
			return
		}
	}

	// 构造更新数据
	updateData := make(map[string]interface{})
	if req.Name != "" {
		updateData["tag_name"] = req.Name
	}
	if req.Color != "" {
		updateData["color"] = req.Color
	}

	// 没有需要更新的字段
	if len(updateData) == 0 {
		utils.Fail(c, errno.ParamError, "请提供需要更新的字段")
		return
	}

	// 更新标签
	err = h.dbHelper.UpdateByCond(&model.BizTag{}, updateData, "id = ?", tagID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "更新标签失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"msg": "更新成功"})
}

// DeleteTag 删除标签
// @Summary 删除标签
// @Description 删除标签并解除与账单的关联
// @Tags 标签模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "标签ID"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "删除成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "标签不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/tag/{id} [delete]
func (h *TagHandler) DeleteTag(c *gin.Context) {
	// 获取标签ID
	tagID := utils.ParseUint64(c.Param("id"))
	if tagID == 0 {
		utils.Fail(c, errno.ParamError, "无效的标签ID")
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查标签是否存在且属于当前用户
	var tag model.BizTag
	exist, err := h.dbHelper.GetByCond(&tag, "id = ? AND user_id = ?", tagID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.TagNotFound)
		return
	}

	// 事务删除标签并解除与账单的关联
	err = h.dbHelper.Transaction(func(tx *gorm.DB) error {
		// 删除标签与账单的关联
		if err := tx.Where("tag_id = ?", tagID).Delete(&model.BizBillTag{}).Error; err != nil {
			return err
		}

		// 删除标签
		return tx.Delete(&model.BizTag{}, tagID).Error
	})

	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.BusinessError, "删除标签失败："+err.Error())
		}
		return
	}

	utils.Success(c, gin.H{"msg": "删除成功"})
}
