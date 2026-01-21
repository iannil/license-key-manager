package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/zrs-products/license-key-manager/internal/models"
	"github.com/zrs-products/license-key-manager/internal/services"
	"github.com/zrs-products/license-key-manager/pkg/response"
)

// AdminHandler 管理 API 处理器
type AdminHandler struct {
	service *services.LicenseService
}

// NewAdminHandler 创建管理处理器实例
func NewAdminHandler(service *services.LicenseService) *AdminHandler {
	return &AdminHandler{service: service}
}

// CreateLicenseRequest 创建授权码请求
type CreateLicenseRequest struct {
	ProductID      string `json:"product_id"`
	UserEmail      string `json:"user_email"`
	OrderID        string `json:"order_id"`
	MaxActivations int    `json:"max_activations"`
	ExpirationDays int    `json:"expiration_days"`
	Prefix         string `json:"prefix"`
}

// CreateLicenseResponse 创建授权码响应
type CreateLicenseResponse struct {
	License *models.License `json:"license"`
}

// CreateLicense 创建授权码
// POST /admin/licenses
func (h *AdminHandler) CreateLicense(c *fiber.Ctx) error {
	var req CreateLicenseRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, response.ErrCodeInvalidRequest, "invalid request body")
	}

	if req.ProductID == "" {
		return response.Error(c, fiber.StatusBadRequest, response.ErrCodeInvalidRequest, "product_id is required")
	}

	var expirationDate *time.Time
	if req.ExpirationDays > 0 {
		exp := time.Now().AddDate(0, 0, req.ExpirationDays)
		expirationDate = &exp
	}

	license, err := h.service.Create(services.CreateLicenseInput{
		ProductID:      req.ProductID,
		UserEmail:      req.UserEmail,
		OrderID:        req.OrderID,
		Platform:       models.PlatformManual,
		MaxActivations: req.MaxActivations,
		ExpirationDate: expirationDate,
		Prefix:         req.Prefix,
	})

	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, response.ErrCodeInternalError, "failed to create license")
	}

	return response.Success(c, CreateLicenseResponse{License: license})
}

// RevokeLicense 吊销授权码
// PUT /admin/licenses/:key/revoke
func (h *AdminHandler) RevokeLicense(c *fiber.Ctx) error {
	key := c.Params("key")
	if key == "" {
		return response.Error(c, fiber.StatusBadRequest, response.ErrCodeInvalidRequest, "license key is required")
	}

	if err := h.service.Revoke(key); err != nil {
		return handleServiceError(c, err)
	}

	return response.Success(c, fiber.Map{"revoked": true})
}

// GetLicense 获取授权详情
// GET /admin/licenses/:key
func (h *AdminHandler) GetLicense(c *fiber.Ctx) error {
	key := c.Params("key")
	if key == "" {
		return response.Error(c, fiber.StatusBadRequest, response.ErrCodeInvalidRequest, "license key is required")
	}

	license, err := h.service.GetByKey(key)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.Success(c, license)
}
