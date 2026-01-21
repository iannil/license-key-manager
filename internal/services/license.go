package services

import (
	"errors"
	"time"

	"github.com/zrs-products/license-key-manager/internal/database"
	"github.com/zrs-products/license-key-manager/internal/models"
	"gorm.io/gorm"
)

// 错误定义
var (
	ErrLicenseNotFound       = errors.New("license not found")
	ErrLicenseInvalid        = errors.New("license is invalid or expired")
	ErrLicenseRevoked        = errors.New("license has been revoked")
	ErrMachineLimitExceeded  = errors.New("machine activation limit exceeded")
	ErrMachineNotFound       = errors.New("machine not found for this license")
	ErrActivationNotFound    = errors.New("activation not found")
)

// LicenseService 授权服务
type LicenseService struct{}

// NewLicenseService 创建授权服务实例
func NewLicenseService() *LicenseService {
	return &LicenseService{}
}

// CreateLicenseInput 创建授权码输入
type CreateLicenseInput struct {
	ProductID      string
	UserEmail      string
	OrderID        string
	Platform       models.LicensePlatform
	MaxActivations int
	ExpirationDate *time.Time
	Prefix         string
}

// Create 创建授权码
func (s *LicenseService) Create(input CreateLicenseInput) (*models.License, error) {
	key, err := GenerateKey(input.Prefix)
	if err != nil {
		return nil, err
	}

	if input.MaxActivations <= 0 {
		input.MaxActivations = 1
	}

	if input.Platform == "" {
		input.Platform = models.PlatformManual
	}

	license := &models.License{
		Key:            key,
		ProductID:      input.ProductID,
		UserEmail:      input.UserEmail,
		OrderID:        input.OrderID,
		Platform:       input.Platform,
		MaxActivations: input.MaxActivations,
		ActivatedCount: 0,
		Status:         models.StatusActive,
		ExpirationDate: input.ExpirationDate,
	}

	if err := database.DB.Create(license).Error; err != nil {
		return nil, err
	}

	return license, nil
}

// ActivateInput 激活输入
type ActivateInput struct {
	Key        string
	MachineID  string
	DeviceName string
	IP         string
}

// ActivateResult 激活结果
type ActivateResult struct {
	License    *models.License
	Activation *models.Activation
	IsNew      bool
}

// Activate 激活授权
func (s *LicenseService) Activate(input ActivateInput) (*ActivateResult, error) {
	// 查找授权
	var license models.License
	if err := database.DB.Where("key = ?", input.Key).First(&license).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLicenseNotFound
		}
		return nil, err
	}

	// 检查授权状态
	if license.Status == models.StatusRevoked {
		return nil, ErrLicenseRevoked
	}

	if !license.IsValid() {
		return nil, ErrLicenseInvalid
	}

	// 检查是否已激活
	var activation models.Activation
	err := database.DB.Where("license_id = ? AND machine_id = ?", license.ID, input.MachineID).First(&activation).Error

	if err == nil {
		// 已激活，更新 LastCheckIn
		activation.LastCheckIn = time.Now()
		activation.DeviceName = input.DeviceName
		activation.IP = input.IP
		database.DB.Save(&activation)

		return &ActivateResult{
			License:    &license,
			Activation: &activation,
			IsNew:      false,
		}, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 新激活，检查限制
	if !license.CanActivate() {
		return nil, ErrMachineLimitExceeded
	}

	// 创建激活记录
	activation = models.Activation{
		LicenseID:   license.ID,
		MachineID:   input.MachineID,
		DeviceName:  input.DeviceName,
		IP:          input.IP,
		LastCheckIn: time.Now(),
	}

	if err := database.DB.Create(&activation).Error; err != nil {
		return nil, err
	}

	// 更新激活计数
	license.ActivatedCount++
	database.DB.Save(&license)

	return &ActivateResult{
		License:    &license,
		Activation: &activation,
		IsNew:      true,
	}, nil
}

// ValidateInput 验证输入
type ValidateInput struct {
	Key       string
	MachineID string
}

// Validate 验证授权
func (s *LicenseService) Validate(input ValidateInput) (*models.License, error) {
	var license models.License
	if err := database.DB.Where("key = ?", input.Key).First(&license).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLicenseNotFound
		}
		return nil, err
	}

	if license.Status == models.StatusRevoked {
		return nil, ErrLicenseRevoked
	}

	if !license.IsValid() {
		return nil, ErrLicenseInvalid
	}

	// 检查机器是否已激活
	var activation models.Activation
	if err := database.DB.Where("license_id = ? AND machine_id = ?", license.ID, input.MachineID).First(&activation).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMachineNotFound
		}
		return nil, err
	}

	// 更新 LastCheckIn
	activation.LastCheckIn = time.Now()
	database.DB.Save(&activation)

	return &license, nil
}

// DeactivateInput 解绑输入
type DeactivateInput struct {
	Key       string
	MachineID string
}

// Deactivate 解绑设备
func (s *LicenseService) Deactivate(input DeactivateInput) error {
	var license models.License
	if err := database.DB.Where("key = ?", input.Key).First(&license).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrLicenseNotFound
		}
		return err
	}

	// 查找激活记录
	var activation models.Activation
	if err := database.DB.Where("license_id = ? AND machine_id = ?", license.ID, input.MachineID).First(&activation).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrActivationNotFound
		}
		return err
	}

	// 删除激活记录
	if err := database.DB.Delete(&activation).Error; err != nil {
		return err
	}

	// 更新激活计数
	if license.ActivatedCount > 0 {
		license.ActivatedCount--
		database.DB.Save(&license)
	}

	return nil
}

// Revoke 吊销授权
func (s *LicenseService) Revoke(key string) error {
	var license models.License
	if err := database.DB.Where("key = ?", key).First(&license).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrLicenseNotFound
		}
		return err
	}

	license.Status = models.StatusRevoked
	return database.DB.Save(&license).Error
}

// GetByKey 根据 Key 获取授权
func (s *LicenseService) GetByKey(key string) (*models.License, error) {
	var license models.License
	if err := database.DB.Preload("Activations").Where("key = ?", key).First(&license).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLicenseNotFound
		}
		return nil, err
	}
	return &license, nil
}

// RevokeByOrderID 根据订单号吊销授权
func (s *LicenseService) RevokeByOrderID(orderID string, platform models.LicensePlatform) error {
	var license models.License
	if err := database.DB.Where("order_id = ? AND platform = ?", orderID, platform).First(&license).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrLicenseNotFound
		}
		return err
	}

	license.Status = models.StatusRevoked
	return database.DB.Save(&license).Error
}
