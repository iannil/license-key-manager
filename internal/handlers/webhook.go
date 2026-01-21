package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/zrs-products/license-key-manager/internal/models"
	"github.com/zrs-products/license-key-manager/internal/services"
	"github.com/zrs-products/license-key-manager/pkg/response"
)

// WebhookHandler Webhook 处理器
type WebhookHandler struct {
	service *services.LicenseService
}

// NewWebhookHandler 创建 Webhook 处理器实例
func NewWebhookHandler(service *services.LicenseService) *WebhookHandler {
	return &WebhookHandler{service: service}
}

// LemonSqueezy Webhook 处理
// POST /webhooks/lemonsqueezy
func (h *WebhookHandler) LemonSqueezy(c *fiber.Ctx) error {
	// LemonSqueezy Webhook Payload
	type LemonSqueezyData struct {
		Attributes struct {
			UserEmail string `json:"user_email"`
			OrderID   int    `json:"order_id"`
			ProductID int    `json:"product_id"`
			Status    string `json:"status"`
		} `json:"attributes"`
	}

	type LemonSqueezyPayload struct {
		Meta struct {
			EventName string `json:"event_name"`
		} `json:"meta"`
		Data LemonSqueezyData `json:"data"`
	}

	var payload LemonSqueezyPayload
	if err := c.BodyParser(&payload); err != nil {
		return response.Error(c, fiber.StatusBadRequest, response.ErrCodeInvalidRequest, "invalid payload")
	}

	switch payload.Meta.EventName {
	case "order_created":
		// 创建新授权码
		license, err := h.service.Create(services.CreateLicenseInput{
			ProductID:      strconv.Itoa(payload.Data.Attributes.ProductID),
			UserEmail:      payload.Data.Attributes.UserEmail,
			OrderID:        strconv.Itoa(payload.Data.Attributes.OrderID),
			Platform:       models.PlatformLemonSqueezy,
			MaxActivations: 1,
		})
		if err != nil {
			return response.Error(c, fiber.StatusInternalServerError, response.ErrCodeInternalError, "failed to create license")
		}
		return response.Success(c, fiber.Map{"license_key": license.Key})

	case "subscription_cancelled", "order_refunded":
		// 根据 OrderID 查找并吊销授权码
		orderID := strconv.Itoa(payload.Data.Attributes.OrderID)
		if err := h.service.RevokeByOrderID(orderID, models.PlatformLemonSqueezy); err != nil {
			if err == services.ErrLicenseNotFound {
				// 订单不存在，可能已被处理或从未创建，返回成功以确认收到
				return response.Success(c, fiber.Map{"status": "not_found"})
			}
			return response.Error(c, fiber.StatusInternalServerError, response.ErrCodeInternalError, "failed to revoke license")
		}
		return response.Success(c, fiber.Map{"status": "revoked"})

	default:
		return response.Success(c, fiber.Map{"status": "ignored"})
	}
}

// Gumroad Webhook 处理
// POST /webhooks/gumroad
func (h *WebhookHandler) Gumroad(c *fiber.Ctx) error {
	// Gumroad 使用 form-urlencoded
	email := c.FormValue("email")
	saleID := c.FormValue("sale_id")
	productID := c.FormValue("product_id")
	refunded := c.FormValue("refunded")

	if refunded == "true" {
		// 根据 saleID 查找并吊销授权码
		if err := h.service.RevokeByOrderID(saleID, models.PlatformGumroad); err != nil {
			if err == services.ErrLicenseNotFound {
				return response.Success(c, fiber.Map{"status": "not_found"})
			}
			return response.Error(c, fiber.StatusInternalServerError, response.ErrCodeInternalError, "failed to revoke license")
		}
		return response.Success(c, fiber.Map{"status": "revoked"})
	}

	// 创建新授权码
	license, err := h.service.Create(services.CreateLicenseInput{
		ProductID:      productID,
		UserEmail:      email,
		OrderID:        saleID,
		Platform:       models.PlatformGumroad,
		MaxActivations: 1,
	})
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, response.ErrCodeInternalError, "failed to create license")
	}

	return response.Success(c, fiber.Map{"license_key": license.Key})
}
