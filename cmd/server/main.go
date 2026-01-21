package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"github.com/zrs-products/license-key-manager/internal/config"
	"github.com/zrs-products/license-key-manager/internal/database"
	"github.com/zrs-products/license-key-manager/internal/handlers"
	"github.com/zrs-products/license-key-manager/internal/middleware"
	"github.com/zrs-products/license-key-manager/internal/services"
)

func main() {
	// 加载 .env 文件（可选）
	_ = godotenv.Load()

	// 加载配置
	cfg := config.Load()

	// 初始化数据库
	if err := database.Init(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// 创建服务
	licenseService := services.NewLicenseService()

	// 创建处理器
	licenseHandler := handlers.NewLicenseHandler(licenseService)
	adminHandler := handlers.NewAdminHandler(licenseService)
	webhookHandler := handlers.NewWebhookHandler(licenseService)

	// 创建 Fiber 应用
	app := fiber.New(fiber.Config{
		AppName:      "License Key Manager",
		ServerHeader: "LKM",
	})

	// 全局中间件
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	// 健康检查
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// 公开 API v1
	v1 := app.Group("/v1")
	{
		licenses := v1.Group("/licenses")
		licenses.Post("/activate", licenseHandler.Activate)
		licenses.Post("/validate", licenseHandler.Validate)
		licenses.Post("/deactivate", licenseHandler.Deactivate)
	}

	// 管理 API
	admin := app.Group("/admin", middleware.AdminAuth(cfg))
	{
		admin.Post("/licenses", adminHandler.CreateLicense)
		admin.Get("/licenses/:key", adminHandler.GetLicense)
		admin.Put("/licenses/:key/revoke", adminHandler.RevokeLicense)
	}

	// Webhook
	webhooks := app.Group("/webhooks")
	{
		webhooks.Post("/lemonsqueezy", middleware.LemonSqueezyWebhook(cfg), webhookHandler.LemonSqueezy)
		webhooks.Post("/gumroad", middleware.GumroadWebhook(cfg), webhookHandler.Gumroad)
	}

	// 优雅关闭
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("Gracefully shutting down...")
		_ = app.Shutdown()
	}()

	// 启动服务器
	addr := ":" + cfg.Port
	log.Printf("Server starting on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
