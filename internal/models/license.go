package models

import (
	"time"

	"gorm.io/gorm"
)

// LicenseStatus 授权状态
type LicenseStatus string

const (
	StatusActive  LicenseStatus = "active"
	StatusRevoked LicenseStatus = "revoked"
	StatusExpired LicenseStatus = "expired"
)

// LicensePlatform 来源平台
type LicensePlatform string

const (
	PlatformManual       LicensePlatform = "manual"
	PlatformGumroad      LicensePlatform = "gumroad"
	PlatformLemonSqueezy LicensePlatform = "lemonsqueezy"
)

// License 授权实体
type License struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	Key            string         `gorm:"uniqueIndex;size:32" json:"key"`
	ProductID      string         `gorm:"size:64;index" json:"product_id"`
	UserEmail      string         `gorm:"size:255" json:"user_email"`
	OrderID        string         `gorm:"size:128" json:"order_id"`
	Platform       LicensePlatform `gorm:"size:32" json:"platform"`
	MaxActivations int            `gorm:"default:1" json:"max_activations"`
	ActivatedCount int            `gorm:"default:0" json:"activated_count"`
	Status         LicenseStatus  `gorm:"size:16;default:active" json:"status"`
	ExpirationDate *time.Time     `json:"expiration_date,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Activations []Activation `gorm:"foreignKey:LicenseID" json:"activations,omitempty"`
}

// IsValid 检查授权是否有效
func (l *License) IsValid() bool {
	if l.Status != StatusActive {
		return false
	}
	if l.ExpirationDate != nil && l.ExpirationDate.Before(time.Now()) {
		return false
	}
	return true
}

// CanActivate 检查是否可以激活新设备
func (l *License) CanActivate() bool {
	return l.IsValid() && l.ActivatedCount < l.MaxActivations
}
