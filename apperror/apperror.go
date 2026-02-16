package apperror

import (
	"fmt"
	"strings"
	"vcost/errno"
)

// AppError 自定义应用错误类型
type AppError struct {
	Code    int    // 错误码
	Message string // 错误信息
	Err     error  // 原始错误
}

// Error 实现error接口
func (e *AppError) Error() string {
	parts := []string{fmt.Sprintf("[错误码: %d] %s", e.Code, e.Message)}
	if e.Err != nil {
		parts = append(parts, fmt.Sprintf("[原始错误]: %v", e.Err))
	}
	return strings.Join(parts, "\n")
}

// Unwrap 实现errors.Unwrap接口
func (e *AppError) Unwrap() error {
	return e.Err
}

// New 创建新的应用错误
func New(code int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// NewParamError 创建参数错误
func NewParamError(message string, err error) *AppError {
	if message == "" {
		message = errno.GetMsg(errno.ParamError)
	}
	return New(errno.ParamError, message, err)
}

// NewDBError 创建数据库错误
func NewDBError(message string, err error) *AppError {
	if message == "" {
		message = errno.GetMsg(errno.DBError)
	}
	return New(errno.DBError, message, err)
}

// NewBusinessError 创建业务逻辑错误
func NewBusinessError(code int, message string, err error) *AppError {
	if code == 0 {
		code = errno.BusinessError
	}
	if message == "" {
		message = errno.GetMsg(code)
	}
	return New(code, message, err)
}

// NewTokenError 创建Token错误
func NewTokenError(message string, err error) *AppError {
	if message == "" {
		message = errno.GetMsg(errno.TokenError)
	}
	return New(errno.TokenError, message, err)
}

// NewPermissionError 创建权限错误
func NewPermissionError(message string, err error) *AppError {
	if message == "" {
		message = errno.GetMsg(errno.PermissionErr)
	}
	return New(errno.PermissionErr, message, err)
}
