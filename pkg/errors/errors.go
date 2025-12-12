package errors

import (
	"fmt"
)

// ErrorType 错误类型
type ErrorType string

const (
	// ErrorTypeNetwork 网络错误
	ErrorTypeNetwork ErrorType = "network_error"
	// ErrorTypeAPI API错误
	ErrorTypeAPI ErrorType = "api_error"
	// ErrorTypeParam 参数错误
	ErrorTypeParam ErrorType = "param_error"
	// ErrorTypeInternal 内部错误
	ErrorTypeInternal ErrorType = "internal_error"
)

// Error 自定义错误类型
type Error struct {
	Type    ErrorType // 错误类型
	Code    int       // 错误码
	Message string    // 错误信息
	Err     error     // 原始错误
}

// Error 实现error接口
func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (code: %d, err: %v)", e.Type, e.Message, e.Code, e.Err)
	}
	return fmt.Sprintf("%s: %s (code: %d)", e.Type, e.Message, e.Code)
}

// Unwrap 实现errors.Unwrap接口
func (e *Error) Unwrap() error {
	return e.Err
}

// Is 实现errors.Is接口
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	if !ok {
		return false
	}
	return e.Type == t.Type && e.Code == t.Code
}

// NewNetworkError 创建网络错误
func NewNetworkError(message string, err error) *Error {
	return &Error{
		Type:    ErrorTypeNetwork,
		Code:    500,
		Message: message,
		Err:     err,
	}
}

// NewAPIError 创建API错误
func NewAPIError(code int, message string) *Error {
	return &Error{
		Type:    ErrorTypeAPI,
		Code:    code,
		Message: message,
	}
}

// NewParamError 创建参数错误
func NewParamError(message string) *Error {
	return &Error{
		Type:    ErrorTypeParam,
		Code:    400,
		Message: message,
	}
}

// NewInternalError 创建内部错误
func NewInternalError(message string, err error) *Error {
	return &Error{
		Type:    ErrorTypeInternal,
		Code:    500,
		Message: message,
		Err:     err,
	}
}
