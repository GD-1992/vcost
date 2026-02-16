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

// CategoryHandler 分类处理器
type CategoryHandler struct {
	*BaseHandler    // 继承基础Handler
	categoryService *service.CategoryService
}

// NewCategoryHandler 创建分类处理器
func NewCategoryHandler(db *gorm.DB) *CategoryHandler {
	return &CategoryHandler{
		BaseHandler:     NewBaseHandler(db),
		categoryService: service.NewCategoryService(db),
	}
}

// CreateCategory 创建分类
// @Summary 创建分类
// @Description 创建新的收支分类，支持自定义图标和颜色
// @Tags 分类模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body dto.CategoryCreateReq true "分类创建信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "创建成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/category [post]
func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	var req dto.CategoryCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 创建分类
	category := model.BizCategory{
		UserID:       userID,
		LedgerID:     req.LedgerID,
		CategoryName: req.CategoryName,
		CategoryType: req.CategoryType,
		Icon:         req.Icon,
		Color:        req.Color,
		Sort:         req.Sort,
		IsSystem:     0, // 非系统分类
	}

	if err := h.categoryService.CreateCategory(&category); err != nil {
		utils.DBError(c, err)
		return
	}

	utils.Success(c, gin.H{
		"category_id":   category.ID,
		"category_name": category.CategoryName,
	})
}

// ListCategory 查询分类列表
// @Summary 查询分类列表
// @Description 查询用户的分类列表，支持按类型和账本筛选
// @Tags 分类模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param type query int false "分类类型：1收入，2支出"
// @Param ledger_id query int false "账本ID"
// @Success 200 {object} dto.Response{data=[]model.BizCategory} "查询成功"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/category [get]
func (h *CategoryHandler) ListCategory(c *gin.Context) {
	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 查询参数
	categoryType := utils.ParseInt(c.DefaultQuery("type", "0"))
	ledgerIDStr := c.Query("ledger_id")

	// 处理ledgerID参数
	var ledgerID *uint64
	if ledgerIDStr != "" {
		parsedID := utils.ParseUint64(ledgerIDStr)
		ledgerID = &parsedID
	}

	// 调用服务层获取分类列表
	categories, err := h.categoryService.ListCategory(userID, int8(categoryType), ledgerID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}

	utils.Success(c, categories)
}

// UpdateCategory 更新分类
// @Summary 更新分类
// @Description 修改分类名称、图标、颜色等信息
// @Tags 分类模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "分类ID"
// @Param req body dto.CategoryUpdateReq true "更新信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "更新成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "分类不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/category/{id} [put]
func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	// 获取分类ID
	categoryID := utils.ParseUint64(c.Param("id"))
	if categoryID == 0 {
		utils.Fail(c, errno.ParamError, "无效的分类ID")
		return
	}

	var req dto.CategoryUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查分类是否存在且属于当前用户
	var category model.BizCategory
	exist, err := h.dbHelper.GetByCond(&category, "id = ? AND user_id = ?", categoryID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.BusinessError, "分类不存在")
		return
	}

	// 检查是否是系统分类
	if category.IsSystem == 1 {
		utils.Fail(c, errno.PermissionErr, "系统分类不可修改")
		return
	}

	// 检查分类名称是否已存在（排除当前分类）
	var existingCategory model.BizCategory
	var cond string
	var args []interface{}

	if category.LedgerID != nil {
		cond = "user_id = ? AND category_name = ? AND category_type = ? AND id != ? AND ledger_id = ? AND deleted = 0"
		args = []interface{}{userID, req.CategoryName, category.CategoryType, categoryID, *category.LedgerID}
	} else {
		cond = "user_id = ? AND category_name = ? AND category_type = ? AND id != ? AND ledger_id IS NULL AND deleted = 0"
		args = []interface{}{userID, req.CategoryName, category.CategoryType, categoryID}
	}

	existing, err := h.dbHelper.GetByCond(&existingCategory, cond, args...)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if existing {
		utils.Fail(c, errno.BusinessError, "分类名称已存在")
		return
	}

	// 构建更新数据
	updateData := make(map[string]interface{})
	if req.CategoryName != "" {
		updateData["category_name"] = req.CategoryName
	}
	if req.Icon != "" {
		updateData["icon"] = req.Icon
	}
	if req.Color != "" {
		updateData["color"] = req.Color
	}
	if req.Sort > 0 {
		updateData["sort"] = req.Sort
	}

	// 执行更新
	if len(updateData) > 0 {
		if err := h.dbHelper.UpdateByID(&model.BizCategory{}, categoryID, updateData); err != nil {
			utils.DBError(c, err)
			return
		}
	}

	utils.Success(c, gin.H{"msg": "分类更新成功"})
}

// DeleteCategory 删除分类
// @Summary 删除分类
// @Description 软删除分类，仅非系统分类可删除
// @Tags 分类模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "分类ID"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "删除成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 404 {object} dto.Response "分类不存在"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/category/{id} [delete]
func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	// 获取分类ID
	categoryID := utils.ParseUint64(c.Param("id"))
	if categoryID == 0 {
		utils.Fail(c, errno.ParamError, "无效的分类ID")
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 检查分类是否存在且属于当前用户
	var category model.BizCategory
	exist, err := h.dbHelper.GetByCond(&category, "id = ? AND user_id = ?", categoryID, userID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.DBError(c, err)
		}
		return
	}
	if !exist {
		utils.Fail(c, errno.BusinessError, "分类不存在")
		return
	}

	// 检查是否是系统分类
	if category.IsSystem == 1 {
		utils.Fail(c, errno.PermissionErr, "系统分类不可删除")
		return
	}

	// 检查分类下是否有账单
	var billCount int64
	if err := h.db.Model(&model.BizBill{}).Where("category_id = ? AND deleted = 0", categoryID).Count(&billCount).Error; err != nil {
		utils.DBError(c, err)
		return
	}
	if billCount > 0 {
		utils.Fail(c, errno.BusinessError, "分类下存在账单，无法删除")
		return
	}

	// 软删除分类
	if err := h.dbHelper.SoftDelete(&model.BizCategory{}, categoryID); err != nil {
		utils.DBError(c, err)
		return
	}

	utils.Success(c, gin.H{"msg": "分类删除成功"})
}
