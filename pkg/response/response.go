package response

import "github.com/gofiber/fiber/v2"

// Response 统一响应结构
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo 错误信息
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Success 成功响应
func Success(c *fiber.Ctx, data interface{}) error {
	return c.JSON(Response{
		Success: true,
		Data:    data,
	})
}

// Error 错误响应
func Error(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	})
}

// 预定义错误码
const (
	ErrCodeInvalidRequest       = "INVALID_REQUEST"
	ErrCodeLicenseNotFound      = "LICENSE_NOT_FOUND"
	ErrCodeLicenseInvalid       = "LICENSE_INVALID"
	ErrCodeLicenseRevoked       = "LICENSE_REVOKED"
	ErrCodeMachineLimitExceeded = "MACHINE_LIMIT_EXCEEDED"
	ErrCodeMachineNotFound      = "MACHINE_NOT_FOUND"
	ErrCodeUnauthorized         = "UNAUTHORIZED"
	ErrCodeInternalError        = "INTERNAL_ERROR"
	ErrCodeInvalidSignature     = "INVALID_SIGNATURE"
)
