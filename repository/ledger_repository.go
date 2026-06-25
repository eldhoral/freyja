package repository

import (
	"context"

	"gorm.io/gorm"

	"voca/domain"
)

type ledgerRepository struct {
	db *gorm.DB
}

func NewLedgerRepository(db *gorm.DB) domain.LedgerRepository {
	return &ledgerRepository{db: db}
}

func (r *ledgerRepository) Append(c context.Context, entry *domain.LedgerEntry) error {
	return r.db.WithContext(c).Create(entry).Error
}

func (r *ledgerRepository) AppendTx(c context.Context, tx *gorm.DB, entry *domain.LedgerEntry) error {
	return tx.WithContext(c).Create(entry).Error
}

func (r *ledgerRepository) SumByWalletID(c context.Context, walletID string) (domain.Decimal, error) {
	var sum domain.Decimal
	err := r.db.WithContext(c).Model(&domain.LedgerEntry{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("wallet_id = ?", walletID).
		Scan(&sum).Error
	return sum, err
}

func (r *ledgerRepository) GetByWalletID(c context.Context, walletID string) ([]domain.LedgerEntry, error) {
	var entries []domain.LedgerEntry
	err := r.db.WithContext(c).Where("wallet_id = ?", walletID).Order("created_at DESC").Find(&entries).Error
	if err != nil {
		return nil, err
	}
	if entries == nil {
		return []domain.LedgerEntry{}, nil
	}
	return entries, nil
}
