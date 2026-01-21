package models

import (
	"time"

	"gorm.io/gorm"
)

// Activation 设备激活记录
type Activation struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	LicenseID   uint           `gorm:"index" json:"license_id"`
	MachineID   string         `gorm:"size:128;index" json:"machine_id"`
	DeviceName  string         `gorm:"size:128" json:"device_name"`
	IP          string         `gorm:"size:64" json:"ip"`
	LastCheckIn time.Time      `json:"last_check_in"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
