package utils

import (
	"net/http"

	"vcost/api/dto"
	"vcost/apperror"
	"vcost/errno"

	"github.com/gin-gonic/gin"
)

// Success 成功响应
// c: Gin上下文
// data: 业务数据
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, dto.Response{
		Code: 0,
		Msg:  errno.GetMsg(0),
		Data: data,
	})
}

// Fail 失败响应
// c: Gin上下文
// code: 错误码
// msg: 自定义错误信息（可选，为空则使用错误码默认信息）
func Fail(c *gin.Context, code int, msg ...string) {
	response := dto.Response{
		Code: code,
		Msg:  errno.GetMsg(code),
	}
	// 如果传入自定义消息，覆盖默认消息
	if len(msg) > 0 && msg[0] != "" {
		response.Msg = msg[0]
	}
	c.JSON(http.StatusOK, response)
}

// ParamError 参数错误响应（快捷方法）
// c: Gin上下文
// err: 参数绑定错误
func ParamError(c *gin.Context, err error) {
	Fail(c, errno.ParamError, errno.GetMsg(errno.ParamError)+"："+err.Error())
}

// DBError 数据库错误响应（快捷方法）
// c: Gin上下文
// err: 数据库错误
func DBError(c *gin.Context, err error) {
	Fail(c, errno.DBError, errno.GetMsg(errno.DBError)+"："+err.Error())
}

// TokenError Token错误响应（快捷方法）
// c: Gin上下文
// msg: 自定义错误信息
func TokenError(c *gin.Context, msg string) {
	Fail(c, errno.TokenError, errno.GetMsg(errno.TokenError)+"："+msg)
}

// AppError 应用错误响应（处理自定义AppError）
// c: Gin上下文
// appErr: 应用错误
func AppError(c *gin.Context, appErr *apperror.AppError) {
	if appErr == nil {
		Fail(c, errno.BusinessError, "未知错误")
		return
	}
	Fail(c, appErr.Code, appErr.Message)
}
