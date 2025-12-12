package core

import (
	"fmt"
)

// ErrorCode 错误码类型
type ErrorCode int

// 错误码定义
const (
	ErrCodeSuccess              ErrorCode = 0    // 成功
	ErrCodeInvalidParams        ErrorCode = 4000 // 参数错误
	ErrCodePlatformNotSupported ErrorCode = 4001 // 平台不支持
	ErrCodeInternalError        ErrorCode = 5000 // 内部错误
	ErrCodeAPIError             ErrorCode = 5001 // API错误
	ErrCodeNetworkError         ErrorCode = 5002 // 网络错误
	ErrCodeTokenError           ErrorCode = 5003 // Token错误
)

// Error 统一错误结构
type Error struct {
	Code    ErrorCode `json:"code"`            // 错误码
	Message string    `json:"message"`         // 错误信息
	Cause   error     `json:"cause,omitempty"` // 原始错误
}

// NewError 创建新的错误
func NewError(code ErrorCode, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

// NewErrorWithCause 创建带有原始错误的新错误
func NewErrorWithCause(code ErrorCode, message string, cause error) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Cause:   cause,
	}
}

// Error 实现error接口
func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// Unwrap 实现errors.Unwrap接口
func (e *Error) Unwrap() error {
	return e.Cause
}
