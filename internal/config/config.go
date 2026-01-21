package config

import (
	"os"
	"strconv"
)

// Config 应用配置
type Config struct {
	// 服务器配置
	Port string

	// 数据库配置
	DBType string
	DBPath string

	// 安全配置
	AdminSecret string

	// Webhook 密钥
	LemonSqueezySecret string
	GumroadPermalink   string

	// 缓存配置
	CacheExpiration int // 分钟
}

// Load 从环境变量加载配置
func Load() *Config {
	return &Config{
		Port:               getEnv("PORT", "8080"),
		DBType:             getEnv("DB_TYPE", "sqlite"),
		DBPath:             getEnv("DB_PATH", "./data/licenses.db"),
		AdminSecret:        getEnv("ADMIN_SECRET", ""),
		LemonSqueezySecret: getEnv("LEMONSQUEEZY_SECRET", ""),
		GumroadPermalink:   getEnv("GUMROAD_PRODUCT_PERMALINK", ""),
		CacheExpiration:    getEnvInt("CACHE_EXPIRATION", 5),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
