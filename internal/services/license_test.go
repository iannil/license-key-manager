package services

import (
	"os"
	"testing"
	"time"

	"github.com/zrs-products/license-key-manager/internal/config"
	"github.com/zrs-products/license-key-manager/internal/database"
	"github.com/zrs-products/license-key-manager/internal/models"
)

func setupTestDB(t *testing.T) func() {
	cfg := &config.Config{
		DBType: "sqlite",
		DBPath: "./test_licenses.db",
	}

	if err := database.Init(cfg); err != nil {
		t.Fatalf("Failed to initialize test database: %v", err)
	}

	return func() {
		database.Close()
		os.Remove("./test_licenses.db")
	}
}

func TestLicenseService_Create(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewLicenseService()

	license, err := service.Create(CreateLicenseInput{
		ProductID:      "test-product",
		UserEmail:      "test@example.com",
		MaxActivations: 3,
	})

	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if license.Key == "" {
		t.Error("Create() license key is empty")
	}

	if license.ProductID != "test-product" {
		t.Errorf("Create() ProductID = %v, want %v", license.ProductID, "test-product")
	}

	if license.MaxActivations != 3 {
		t.Errorf("Create() MaxActivations = %v, want %v", license.MaxActivations, 3)
	}

	if license.Status != models.StatusActive {
		t.Errorf("Create() Status = %v, want %v", license.Status, models.StatusActive)
	}
}

func TestLicenseService_Activate(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewLicenseService()

	// 创建授权
	license, _ := service.Create(CreateLicenseInput{
		ProductID:      "test-product",
		MaxActivations: 2,
	})

	// 第一次激活
	result, err := service.Activate(ActivateInput{
		Key:        license.Key,
		MachineID:  "machine-1",
		DeviceName: "Test Device 1",
		IP:         "127.0.0.1",
	})

	if err != nil {
		t.Fatalf("Activate() error = %v", err)
	}

	if !result.IsNew {
		t.Error("Activate() IsNew should be true for first activation")
	}

	// 重复激活同一机器
	result, err = service.Activate(ActivateInput{
		Key:        license.Key,
		MachineID:  "machine-1",
		DeviceName: "Test Device 1",
		IP:         "127.0.0.1",
	})

	if err != nil {
		t.Fatalf("Activate() error = %v", err)
	}

	if result.IsNew {
		t.Error("Activate() IsNew should be false for same machine")
	}

	// 第二台机器激活
	result, err = service.Activate(ActivateInput{
		Key:        license.Key,
		MachineID:  "machine-2",
		DeviceName: "Test Device 2",
		IP:         "127.0.0.1",
	})

	if err != nil {
		t.Fatalf("Activate() error = %v", err)
	}

	if !result.IsNew {
		t.Error("Activate() IsNew should be true for second machine")
	}

	// 第三台机器（超出限制）
	_, err = service.Activate(ActivateInput{
		Key:        license.Key,
		MachineID:  "machine-3",
		DeviceName: "Test Device 3",
		IP:         "127.0.0.1",
	})

	if err != ErrMachineLimitExceeded {
		t.Errorf("Activate() error = %v, want %v", err, ErrMachineLimitExceeded)
	}
}

func TestLicenseService_Validate(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewLicenseService()

	// 创建并激活授权
	license, _ := service.Create(CreateLicenseInput{
		ProductID: "test-product",
	})

	service.Activate(ActivateInput{
		Key:       license.Key,
		MachineID: "machine-1",
	})

	// 验证已激活的机器
	_, err := service.Validate(ValidateInput{
		Key:       license.Key,
		MachineID: "machine-1",
	})

	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	// 验证未激活的机器
	_, err = service.Validate(ValidateInput{
		Key:       license.Key,
		MachineID: "machine-unknown",
	})

	if err != ErrMachineNotFound {
		t.Errorf("Validate() error = %v, want %v", err, ErrMachineNotFound)
	}
}

func TestLicenseService_Deactivate(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewLicenseService()

	// 创建并激活授权
	license, _ := service.Create(CreateLicenseInput{
		ProductID:      "test-product",
		MaxActivations: 2,
	})

	service.Activate(ActivateInput{
		Key:       license.Key,
		MachineID: "machine-1",
	})

	// 解绑
	err := service.Deactivate(DeactivateInput{
		Key:       license.Key,
		MachineID: "machine-1",
	})

	if err != nil {
		t.Fatalf("Deactivate() error = %v", err)
	}

	// 验证解绑后不能通过验证
	_, err = service.Validate(ValidateInput{
		Key:       license.Key,
		MachineID: "machine-1",
	})

	if err != ErrMachineNotFound {
		t.Errorf("Validate() after deactivate error = %v, want %v", err, ErrMachineNotFound)
	}
}

func TestLicenseService_Revoke(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewLicenseService()

	license, _ := service.Create(CreateLicenseInput{
		ProductID: "test-product",
	})

	// 吊销
	err := service.Revoke(license.Key)
	if err != nil {
		t.Fatalf("Revoke() error = %v", err)
	}

	// 尝试激活吊销的授权
	_, err = service.Activate(ActivateInput{
		Key:       license.Key,
		MachineID: "machine-1",
	})

	if err != ErrLicenseRevoked {
		t.Errorf("Activate() on revoked license error = %v, want %v", err, ErrLicenseRevoked)
	}
}

func TestLicenseService_Expiration(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewLicenseService()

	// 创建已过期的授权
	expiredTime := time.Now().Add(-24 * time.Hour)
	license, _ := service.Create(CreateLicenseInput{
		ProductID:      "test-product",
		ExpirationDate: &expiredTime,
	})

	// 尝试激活过期的授权
	_, err := service.Activate(ActivateInput{
		Key:       license.Key,
		MachineID: "machine-1",
	})

	if err != ErrLicenseInvalid {
		t.Errorf("Activate() on expired license error = %v, want %v", err, ErrLicenseInvalid)
	}
}

func TestLicenseService_RevokeByOrderID(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewLicenseService()

	// 创建授权（模拟 LemonSqueezy 订单）
	license, _ := service.Create(CreateLicenseInput{
		ProductID: "test-product",
		OrderID:   "12345",
		Platform:  models.PlatformLemonSqueezy,
	})

	// 根据订单号吊销
	err := service.RevokeByOrderID("12345", models.PlatformLemonSqueezy)
	if err != nil {
		t.Fatalf("RevokeByOrderID() error = %v", err)
	}

	// 验证授权已被吊销
	_, err = service.Activate(ActivateInput{
		Key:       license.Key,
		MachineID: "machine-1",
	})

	if err != ErrLicenseRevoked {
		t.Errorf("Activate() on revoked license error = %v, want %v", err, ErrLicenseRevoked)
	}

	// 尝试吊销不存在的订单
	err = service.RevokeByOrderID("nonexistent", models.PlatformLemonSqueezy)
	if err != ErrLicenseNotFound {
		t.Errorf("RevokeByOrderID() on nonexistent order error = %v, want %v", err, ErrLicenseNotFound)
	}

	// 验证平台隔离：使用错误的平台应找不到授权
	license2, _ := service.Create(CreateLicenseInput{
		ProductID: "test-product",
		OrderID:   "67890",
		Platform:  models.PlatformGumroad,
	})

	err = service.RevokeByOrderID("67890", models.PlatformLemonSqueezy)
	if err != ErrLicenseNotFound {
		t.Errorf("RevokeByOrderID() with wrong platform error = %v, want %v", err, ErrLicenseNotFound)
	}

	// 使用正确的平台应该能找到
	err = service.RevokeByOrderID("67890", models.PlatformGumroad)
	if err != nil {
		t.Fatalf("RevokeByOrderID() with correct platform error = %v", err)
	}

	// 验证 license2 已被吊销
	revokedLicense, _ := service.GetByKey(license2.Key)
	if revokedLicense.Status != models.StatusRevoked {
		t.Errorf("License status = %v, want %v", revokedLicense.Status, models.StatusRevoked)
	}
}
