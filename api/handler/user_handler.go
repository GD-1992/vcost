package handler

import (
	"strconv"
	"time"
	"vcost/api/dto"
	"vcost/api/service"
	"vcost/apperror"
	"vcost/crypto"
	"vcost/errno"
	"vcost/jwt"
	"vcost/middleware"
	"vcost/model"
	"vcost/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// UserHandler 用户处理器
type UserHandler struct {
	*BaseHandler // 继承基础Handler
	userService  *service.UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{
		BaseHandler: NewBaseHandler(db),
		userService: service.NewUserService(db),
	}
}

// Register 用户注册
// @Summary 用户注册
// @Description 用户注册接口，支持用户名密码注册，密码会进行bcrypt加密
// @Tags 用户模块
// @Accept json
// @Produce json
// @Param req body dto.UserRegisterReq true "注册信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "注册成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/user/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.UserRegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 检查密码强度
	if !crypto.CheckPasswordStrength(req.Password) {
		utils.Fail(c, errno.ParamError, "密码强度不足：需至少8位，包含字母和数字")
		return
	}

	// 检查用户是否已存在
	var existUser model.SysUser
	exist, err := h.dbHelper.GetByCond(&existUser, "username = ?", req.Username)
	if err != nil {
		utils.DBError(c, err)
		return
	}
	if exist {
		utils.Fail(c, errno.UserExist)
		return
	}

	// 密码加密
	hashedPwd, err := crypto.EncryptPassword(req.Password)
	if err != nil {
		utils.Fail(c, errno.BusinessError, "密码加密失败："+err.Error())
		return
	}

	// 创建用户
	user := model.SysUser{
		Username:   req.Username,
		Password:   hashedPwd,
		Nickname:   req.Nickname,
		Phone:      req.Phone,
		MemberType: 0, // 默认免费会员
		Status:     1,
	}
	if err := h.dbHelper.Create(&user); err != nil {
		utils.DBError(c, err)
		return
	}

	utils.Success(c, gin.H{
		"user_id": user.ID,
		"tips":    "请使用用户名和密码登录",
	})
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录接口，验证用户名密码，生成JWT访问令牌和刷新令牌
// @Tags 用户模块
// @Accept json
// @Produce json
// @Param req body dto.UserLoginReq true "登录信息"
// @Success 200 {object} dto.Response{data=dto.UserLoginResp} "登录成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "用户名或密码错误"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/user/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req dto.UserLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 查询用户
	var user model.SysUser
	exist, err := h.dbHelper.GetByCond(&user, "username = ? AND status = 1", req.Username)
	if err != nil {
		utils.DBError(c, err)
		return
	}
	if !exist {
		utils.Fail(c, errno.UserNotFound, "用户不存在或已被禁用")
		return
	}

	// 验证密码
	if !crypto.VerifyPassword(user.Password, req.Password) {
		utils.Fail(c, errno.PasswordError)
		return
	}

	// 更新最后登录时间
	now := time.Now()
	if err := h.db.Model(&model.SysUser{}).Where("id = ?", user.ID).Update("last_login_time", &now).Error; err != nil {
		// 更新失败不影响登录流程，只记录错误
		// 实际项目中可以添加日志记录
	}

	// 生成JWT Token
	jwtConfig := jwt.NewJWTConfig()
	accessToken, err := jwtConfig.GenerateAccessToken(user.ID, user.Username, user.MemberType)
	if err != nil {
		utils.Fail(c, errno.BusinessError, "生成访问令牌失败："+err.Error())
		return
	}

	// 生成刷新令牌
	refreshToken, err := jwtConfig.GenerateRefreshToken(user.ID)
	if err != nil {
		utils.Fail(c, errno.BusinessError, "生成刷新令牌失败："+err.Error())
		return
	}

	// 返回结果
	utils.Success(c, dto.UserLoginResp{
		Token:            accessToken,
		RefreshToken:     refreshToken,
		UserID:           user.ID,
		Nickname:         user.Nickname,
		MemberType:       user.MemberType,
		MemberExpireTime: user.MemberExpireTime,
		ExpireIn:         int64(jwtConfig.AccessExpireHour * 3600),
	})
}

// RefreshToken 刷新访问令牌
// @Summary 刷新访问令牌
// @Description 使用刷新令牌生成新的访问令牌
// @Tags 用户模块
// @Accept json
// @Produce json
// @Param req body dto.RefreshTokenReq true "刷新令牌信息"
// @Success 200 {object} dto.Response{data=dto.RefreshTokenResp} "刷新成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "刷新令牌无效"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/user/refresh-token [post]
func (h *UserHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 初始化JWT配置
	jwtConfig := jwt.NewJWTConfig()

	// 验证刷新令牌有效性
	valid, claims := jwtConfig.ValidateTokenType(req.RefreshToken, "refresh")
	if !valid {
		utils.TokenError(c, "无效的刷新令牌")
		return
	}

	// 校验用户是否存在
	var user model.SysUser
	exist, err := h.dbHelper.GetByCond(&user, "id = ? AND status = 1", claims.UserID)
	if err != nil {
		utils.DBError(c, err)
		return
	}
	if !exist {
		utils.Fail(c, errno.UserNotFound, "用户不存在或已被禁用")
		return
	}

	// 生成新的访问令牌
	newAccessToken, err := jwtConfig.GenerateAccessToken(user.ID, user.Username, user.MemberType)
	if err != nil {
		utils.Fail(c, errno.BusinessError, "生成新令牌失败："+err.Error())
		return
	}

	// 返回结果
	utils.Success(c, dto.RefreshTokenResp{
		AccessToken: newAccessToken,
		ExpireIn:    int64(jwtConfig.AccessExpireHour * 3600),
	})
}

// GetUserInfo 获取用户信息
// @Summary 获取用户信息
// @Description 根据用户ID获取用户详细信息
// @Tags 用户模块
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} dto.Response{data=dto.UserInfoResp} "获取成功"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/user/info [get]
func (h *UserHandler) GetUserInfo(c *gin.Context) {
	// 从上下文获取用户ID
	userID := middleware.GetUserID(c)

	// 尝试从缓存获取用户信息
	cacheKey := "user:info:" + strconv.FormatUint(userID, 10)
	if cachedUser, found := utils.GlobalCache.Get(cacheKey); found {
		utils.Success(c, cachedUser)
		return
	}

	// 调用服务层获取用户信息
	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		utils.DBError(c, err)
		return
	}
	if user == nil {
		utils.Fail(c, errno.UserNotFound)
		return
	}

	// 构造响应数据
	userInfo := dto.UserInfoResp{
		UserID:           user.ID,
		Username:         user.Username,
		Nickname:         user.Nickname,
		Avatar:           user.Avatar,
		Email:            user.Email,
		Phone:            user.Phone,
		MemberType:       user.MemberType,
		MemberExpireTime: user.MemberExpireTime,
		Status:           user.Status,
		CreateTime:       user.CreateTime,
	}

	// 缓存用户信息，有效期5分钟
	utils.GlobalCache.Set(cacheKey, userInfo, 5*time.Minute)

	utils.Success(c, userInfo)
}

// UpdateUserInfo 更新用户信息
// @Summary 更新用户信息
// @Description 更新用户昵称、头像、邮箱、手机号等信息
// @Tags 用户模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body dto.UserUpdateReq true "更新信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "更新成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/user/update [put]
func (h *UserHandler) UpdateUserInfo(c *gin.Context) {
	var req dto.UserUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 构造更新数据
	updateData := make(map[string]interface{})
	if req.Nickname != "" {
		updateData["nickname"] = req.Nickname
	}
	if req.Avatar != "" {
		updateData["avatar"] = req.Avatar
	}
	if req.Email != "" {
		updateData["email"] = req.Email
	}
	if req.Phone != "" {
		updateData["phone"] = req.Phone
	}

	// 没有需要更新的字段
	if len(updateData) == 0 {
		utils.Fail(c, errno.ParamError, "请提供需要更新的字段")
		return
	}

	// 调用服务层更新用户信息
	if err := h.userService.UpdateUserInfo(userID, updateData); err != nil {
		utils.DBError(c, err)
		return
	}

	// 清除用户信息缓存
	cacheKey := "user:info:" + strconv.FormatUint(userID, 10)
	utils.GlobalCache.Delete(cacheKey)

	utils.Success(c, gin.H{"msg": "更新成功"})
}

// ChangePassword 修改密码
// @Summary 修改密码
// @Description 修改用户密码，需要验证旧密码，新密码会进行bcrypt加密
// @Tags 用户模块
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body dto.ChangePasswordReq true "修改密码信息"
// @Success 200 {object} dto.Response{data=map[string]interface{}} "修改成功"
// @Failure 400 {object} dto.Response "请求参数错误"
// @Failure 401 {object} dto.Response "未授权或旧密码错误"
// @Failure 500 {object} dto.Response "服务器内部错误"
// @Router /api/v1/user/change-pwd [post]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, err)
		return
	}

	// 校验新旧密码是否一致
	if req.OldPassword == req.NewPassword {
		utils.Fail(c, errno.ParamError, "新密码不能与旧密码相同")
		return
	}

	// 校验新密码强度
	if !crypto.CheckPasswordStrength(req.NewPassword) {
		utils.Fail(c, errno.ParamError, "新密码强度不足：需至少8位，包含字母和数字")
		return
	}

	// 获取当前用户ID
	userID := middleware.GetUserID(c)

	// 调用服务层修改密码
	if err := h.userService.ChangePassword(userID, req.OldPassword, req.NewPassword); err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			utils.AppError(c, appErr)
		} else {
			utils.Fail(c, errno.PasswordError, "旧密码错误")
		}
		return
	}

	// 将旧Token加入黑名单
	token, exists := c.Get("token")
	if exists {
		tokenString := token.(string)

		// 解析Token获取过期时间
		jwtConfig := jwt.NewJWTConfig()
		claims, err := jwtConfig.ParseToken(tokenString)
		if err == nil {
			// 创建Token黑名单记录
			tokenBlacklist := model.SysTokenBlacklist{
				Token:     tokenString,
				TokenID:   claims.ID,
				UserID:    userID,
				ExpiresAt: claims.ExpiresAt.Time,
			}

			// 存入数据库
			if err := h.dbHelper.Create(&tokenBlacklist); err != nil {
				// 加入黑名单失败不影响密码修改，只记录错误
				// 实际项目中可以添加日志记录
			}
		}
	}

	utils.Success(c, gin.H{"msg": "密码修改成功，请重新登录"})
}
