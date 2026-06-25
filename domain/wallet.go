package domain

import (
	"context"

	"gorm.io/gorm"
)

type WalletStatus string

const (
	WalletStatusActive    WalletStatus = "ACTIVE"
	WalletStatusSuspended WalletStatus = "SUSPENDED"
)

type Wallet struct {
	ID       string       `gorm:"primaryKey;type:text" json:"id"`
	OwnerID  string       `gorm:"not null;type:text;uniqueIndex:idx_owner_currency" json:"owner_id"`
	Currency string       `gorm:"not null;type:text;uniqueIndex:idx_owner_currency" json:"currency"`
	Balance  Decimal      `gorm:"type:numeric(20,2);not null;default:0" json:"balance"`
	Status   WalletStatus `gorm:"type:text;not null;default:ACTIVE" json:"status"`
}

func (Wallet) TableName() string {
	return "wallets"
}

type WalletRepository interface {
	Create(c context.Context, wallet *Wallet) error
	GetByID(c context.Context, id string) (Wallet, error)
	GetByOwnerAndCurrency(c context.Context, ownerID string, currency string) (Wallet, error)
	UpdateBalance(c context.Context, id string, newBalance Decimal) error
	UpdateStatus(c context.Context, id string, status WalletStatus) error
	GetByIDForUpdate(c context.Context, tx *gorm.DB, id string) (Wallet, error)
	UpdateBalanceTx(c context.Context, tx *gorm.DB, id string, newBalance Decimal) error
	UpdateStatusTx(c context.Context, tx *gorm.DB, id string, status WalletStatus) error
}
