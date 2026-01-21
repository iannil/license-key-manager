package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"github.com/gofiber/fiber/v2"
	"github.com/zrs-products/license-key-manager/internal/config"
	"github.com/zrs-products/license-key-manager/pkg/response"
)

// LemonSqueezyWebhook LemonSqueezy Webhook 签名验证
func LemonSqueezyWebhook(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if cfg.LemonSqueezySecret == "" {
			// 未配置密钥，跳过验证
			return c.Next()
		}

		signature := c.Get("X-Signature")
		if signature == "" {
			return response.Error(c, fiber.StatusUnauthorized, response.ErrCodeInvalidSignature, "missing signature")
		}

		// 验证 HMAC-SHA256 签名
		body := c.Body()
		mac := hmac.New(sha256.New, []byte(cfg.LemonSqueezySecret))
		mac.Write(body)
		expectedMAC := hex.EncodeToString(mac.Sum(nil))

		if !hmac.Equal([]byte(signature), []byte(expectedMAC)) {
			return response.Error(c, fiber.StatusUnauthorized, response.ErrCodeInvalidSignature, "invalid signature")
		}

		return c.Next()
	}
}

// GumroadWebhook Gumroad Webhook 验证
// Gumroad 不使用签名验证，而是通过 product_permalink 匹配
func GumroadWebhook(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if cfg.GumroadPermalink == "" {
			// 未配置，跳过验证
			return c.Next()
		}

		permalink := c.FormValue("product_permalink")
		if permalink != cfg.GumroadPermalink {
			return response.Error(c, fiber.StatusUnauthorized, response.ErrCodeInvalidSignature, "product mismatch")
		}

		return c.Next()
	}
}
