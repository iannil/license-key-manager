package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/zrs-products/license-key-manager/internal/services"
	"github.com/zrs-products/license-key-manager/pkg/response"
)

// LicenseHandler 公开 API 处理器
type LicenseHandler struct {
	service *services.LicenseService
}

// NewLicenseHandler 创建处理器实例
func NewLicenseHandler(service *services.LicenseService) *LicenseHandler {
	return &LicenseHandler{service: service}
}

// ActivateRequest 激活请求
type ActivateRequest struct {
	Key        string `json:"key"`
	MachineID  string `json:"machine_id"`
	DeviceName string `json:"device_name"`
}

// ActivateResponse 激活响应
type ActivateResponse struct {
	Valid     bool   `json:"valid"`
	LicenseID uint   `json:"license_id"`
	ProductID string `json:"product_id"`
	IsNew     bool   `json:"is_new_activation"`
}

// Activate 激活授权
// POST /v1/licenses/activate
func (h *LicenseHandler) Activate(c *fiber.Ctx) error {
	var req ActivateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, response.ErrCodeInvalidRequest, "invalid request body")
	}

	if req.Key == "" || req.MachineID == "" {
		return response.Error(c, fiber.StatusBadRequest, response.ErrCodeInvalidRequest, "key and machine_id are required")
	}

	result, err := h.service.Activate(services.ActivateInput{
		Key:        req.Key,
		MachineID:  req.MachineID,
		DeviceName: req.DeviceName,
		IP:         c.IP(),
	})

	if err != nil {
		return handleServiceError(c, err)
	}

	return response.Success(c, ActivateResponse{
		Valid:     true,
		LicenseID: result.License.ID,
		ProductID: result.License.ProductID,
		IsNew:     result.IsNew,
	})
}

// ValidateRequest 验证请求
type ValidateRequest struct {
	Key       string `json:"key"`
	MachineID string `json:"machine_id"`
}

// ValidateResponse 验证响应
type ValidateResponse struct {
	Valid     bool   `json:"valid"`
	ProductID string `json:"product_id"`
}

// Validate 验证授权
// POST /v1/licenses/validate
func (h *LicenseHandler) Validate(c *fiber.Ctx) error {
	var req ValidateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, response.ErrCodeInvalidRequest, "invalid request body")
	}

	if req.Key == "" || req.MachineID == "" {
		return response.Error(c, fiber.StatusBadRequest, response.ErrCodeInvalidRequest, "key and machine_id are required")
	}

	license, err := h.service.Validate(services.ValidateInput{
		Key:       req.Key,
		MachineID: req.MachineID,
	})

	if err != nil {
		return handleServiceError(c, err)
	}

	return response.Success(c, ValidateResponse{
		Valid:     true,
		ProductID: license.ProductID,
	})
}

// DeactivateRequest 解绑请求
type DeactivateRequest struct {
	Key       string `json:"key"`
	MachineID string `json:"machine_id"`
}

// Deactivate 解绑设备
// POST /v1/licenses/deactivate
func (h *LicenseHandler) Deactivate(c *fiber.Ctx) error {
	var req DeactivateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, response.ErrCodeInvalidRequest, "invalid request body")
	}

	if req.Key == "" || req.MachineID == "" {
		return response.Error(c, fiber.StatusBadRequest, response.ErrCodeInvalidRequest, "key and machine_id are required")
	}

	if err := h.service.Deactivate(services.DeactivateInput{
		Key:       req.Key,
		MachineID: req.MachineID,
	}); err != nil {
		return handleServiceError(c, err)
	}

	return response.Success(c, fiber.Map{"deactivated": true})
}

// handleServiceError 处理服务层错误
func handleServiceError(c *fiber.Ctx, err error) error {
	switch err {
	case services.ErrLicenseNotFound:
		return response.Error(c, fiber.StatusNotFound, response.ErrCodeLicenseNotFound, "license not found")
	case services.ErrLicenseInvalid:
		return response.Error(c, fiber.StatusForbidden, response.ErrCodeLicenseInvalid, "license is invalid or expired")
	case services.ErrLicenseRevoked:
		return response.Error(c, fiber.StatusForbidden, response.ErrCodeLicenseRevoked, "license has been revoked")
	case services.ErrMachineLimitExceeded:
		return response.Error(c, fiber.StatusForbidden, response.ErrCodeMachineLimitExceeded, "machine activation limit exceeded")
	case services.ErrMachineNotFound:
		return response.Error(c, fiber.StatusForbidden, response.ErrCodeMachineNotFound, "machine not activated for this license")
	case services.ErrActivationNotFound:
		return response.Error(c, fiber.StatusNotFound, response.ErrCodeMachineNotFound, "activation not found")
	default:
		return response.Error(c, fiber.StatusInternalServerError, response.ErrCodeInternalError, "internal server error")
	}
}
