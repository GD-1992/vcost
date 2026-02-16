package middleware

import (
	"net/http"
	"strings"

	"vcost/api/dto"
	"vcost/errno"
	"vcost/jwt"
	"vcost/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// JWTMiddlewareWithDB JWT鉴权中间件（带数据库连接）
func JWTMiddlewareWithDB(db *gorm.DB) gin.HandlerFunc {
	jwtConfig := jwt.NewJWTConfig()

	return func(c *gin.Context) {
		// 1. 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusOK, dto.Response{
				Code: errno.TokenError,
				Msg:  errno.GetMsg(errno.TokenError) + "：未提供token",
			})
			c.Abort()
			return
		}

		// 2. 解析Bearer Token
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusOK, dto.Response{
				Code: errno.TokenError,
				Msg:  errno.GetMsg(errno.TokenError) + "：token格式错误（应为Bearer + token）",
			})
			c.Abort()
			return
		}

		// 3. 验证并解析token
		tokenString := parts[1]
		claims, err := jwtConfig.ParseToken(tokenString)
		if err != nil {
			c.JSON(http.StatusOK, dto.Response{
				Code: errno.TokenError,
				Msg:  errno.GetMsg(errno.TokenError) + "：" + err.Error(),
			})
			c.Abort()
			return
		}

		// 4. 检查Token是否在黑名单中
		var blacklistEntry model.SysTokenBlacklist
		result := db.Where("token = ?", tokenString).First(&blacklistEntry)
		if result.RowsAffected > 0 {
			c.JSON(http.StatusOK, dto.Response{
				Code: errno.TokenError,
				Msg:  errno.GetMsg(errno.TokenError) + "：token已被禁用",
			})
			c.Abort()
			return
		}

		// 5. 将用户信息存入上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("member_type", claims.MemberType)
		c.Set("token", tokenString) // 存储Token，用于后续操作（如修改密码时加入黑名单）

		// 6. 继续处理请求
		c.Next()
	}
}

// JWTMiddleware JWT鉴权中间件
func JWTMiddleware() gin.HandlerFunc {
	jwtConfig := jwt.NewJWTConfig()

	return func(c *gin.Context) {
		// 1. 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusOK, dto.Response{
				Code: errno.TokenError,
				Msg:  errno.GetMsg(errno.TokenError) + "：未提供token",
			})
			c.Abort()
			return
		}

		// 2. 解析Bearer Token
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusOK, dto.Response{
				Code: errno.TokenError,
				Msg:  errno.GetMsg(errno.TokenError) + "：token格式错误（应为Bearer + token）",
			})
			c.Abort()
			return
		}

		// 3. 验证并解析token
		tokenString := parts[1]
		claims, err := jwtConfig.ParseToken(tokenString)
		if err != nil {
			c.JSON(http.StatusOK, dto.Response{
				Code: errno.TokenError,
				Msg:  errno.GetMsg(errno.TokenError) + "：" + err.Error(),
			})
			c.Abort()
			return
		}

		// 4. 将用户信息存入上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("member_type", claims.MemberType)

		// 5. 继续处理请求
		c.Next()
	}
}

// GetUserID 从上下文获取用户ID（简化代码）
func GetUserID(c *gin.Context) uint64 {
	userID, _ := c.Get("user_id")
	return userID.(uint64)
}

// GetMemberType 从上下文获取会员类型
func GetMemberType(c *gin.Context) int8 {
	memberType, _ := c.Get("member_type")
	return memberType.(int8)
}
