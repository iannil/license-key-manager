package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/zrs-products/license-key-manager/internal/config"
	"github.com/zrs-products/license-key-manager/pkg/response"
)

// AdminAuth Admin 认证中间件
func AdminAuth(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if cfg.AdminSecret == "" {
			return response.Error(c, fiber.StatusInternalServerError, response.ErrCodeInternalError, "admin secret not configured")
		}

		secret := c.Get("X-Admin-Secret")
		if secret == "" {
			secret = c.Get("Authorization")
		}

		if secret != cfg.AdminSecret {
			return response.Error(c, fiber.StatusUnauthorized, response.ErrCodeUnauthorized, "invalid admin secret")
		}

		return c.Next()
	}
}
