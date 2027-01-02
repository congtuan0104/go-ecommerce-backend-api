package model

import (
	"time"
)

type AccountType string

const (
	AccountTypeCustomer AccountType = "CUSTOMER"
	AccountTypeEmployee AccountType = "EMPLOYEE"
)

type AccountStatus string

const (
	AccountStatusPendingVerification AccountStatus = "PENDING_VERIFICATION"
	AccountStatusActive              AccountStatus = "ACTIVE"
	AccountStatusDisabled            AccountStatus = "DISABLED"
)

type Account struct {
	ID           int64 `gorm:"primaryKey;autoIncrement"`
	Email        string
	PasswordHash string `json:"-"` // không trả về field trong json
	AccountType  AccountType
	Status       AccountStatus `gorm:"default:PENDING_VERIFICATION"`

	EmailVerifiedAt *time.Time
	LastLoginAt     *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Account) TableName() string {
	return "accounts"
}
