package domain

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type LedgerEntryType string

const (
	LedgerEntryTypeTopUp    LedgerEntryType = "TOPUP"
	LedgerEntryTypePayment  LedgerEntryType = "PAYMENT"
	LedgerEntryTypeTransfer LedgerEntryType = "TRANSFER"
)

type LedgerEntry struct {
	ID              string          `gorm:"primaryKey;type:text" json:"id"`
	WalletID        string          `gorm:"not null;type:text;index" json:"wallet_id"`
	EntryType       LedgerEntryType `gorm:"type:text;not null" json:"entry_type"`
	Amount          Decimal         `gorm:"type:numeric(20,2);not null" json:"amount"`
	Currency        string          `gorm:"type:text;not null" json:"currency"`
	RelatedWalletID string          `gorm:"type:text" json:"related_wallet_id,omitempty"`
	CreatedAt       time.Time       `gorm:"autoCreateTime" json:"created_at"`
}

func (LedgerEntry) TableName() string {
	return "ledger_entries"
}

type LedgerRepository interface {
	Append(c context.Context, entry *LedgerEntry) error
	AppendTx(c context.Context, tx *gorm.DB, entry *LedgerEntry) error
	SumByWalletID(c context.Context, walletID string) (Decimal, error)
	GetByWalletID(c context.Context, walletID string) ([]LedgerEntry, error)
}
