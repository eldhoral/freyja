package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"voca/domain"
)

// isUniqueViolation reports whether err is a unique-constraint violation.
// Works for both PostgreSQL (SQLSTATE 23505) and SQLite ("UNIQUE constraint failed").
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "duplicate key value violates unique constraint") ||
		strings.Contains(msg, "UNIQUE constraint failed") ||
		strings.Contains(msg, "SQLSTATE 23505")
}

type walletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) domain.WalletRepository {
	return &walletRepository{db: db}
}

func (r *walletRepository) Create(c context.Context, wallet *domain.Wallet) error {
	err := r.db.WithContext(c).Create(wallet).Error
	if err != nil && isUniqueViolation(err) {
		return domain.ErrWalletAlreadyExists
	}
	return err
}

func (r *walletRepository) GetByID(c context.Context, id string) (domain.Wallet, error) {
	var w domain.Wallet
	err := r.db.WithContext(c).Where("id = ?", id).First(&w).Error
	if err == gorm.ErrRecordNotFound {
		return w, domain.ErrWalletNotFound
	}
	return w, err
}

func (r *walletRepository) GetByOwnerAndCurrency(c context.Context, ownerID string, currency string) (domain.Wallet, error) {
	var w domain.Wallet
	err := r.db.WithContext(c).Where("owner_id = ? AND currency = ?", ownerID, currency).First(&w).Error
	if err == gorm.ErrRecordNotFound {
		return w, domain.ErrWalletNotFound
	}
	return w, err
}

func (r *walletRepository) UpdateBalance(c context.Context, id string, newBalance domain.Decimal) error {
	result := r.db.WithContext(c).Model(&domain.Wallet{}).Where("id = ?", id).Update("balance", newBalance)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrWalletNotFound
	}
	return nil
}

func (r *walletRepository) UpdateStatus(c context.Context, id string, status domain.WalletStatus) error {
	result := r.db.WithContext(c).Model(&domain.Wallet{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrWalletNotFound
	}
	return nil
}

func (r *walletRepository) GetByIDForUpdate(c context.Context, tx *gorm.DB, id string) (domain.Wallet, error) {
	var w domain.Wallet
	err := tx.WithContext(c).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&w).Error
	if err == gorm.ErrRecordNotFound {
		return w, domain.ErrWalletNotFound
	}
	return w, err
}

func (r *walletRepository) UpdateBalanceTx(c context.Context, tx *gorm.DB, id string, newBalance domain.Decimal) error {
	result := tx.WithContext(c).Model(&domain.Wallet{}).Where("id = ?", id).Update("balance", newBalance)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrWalletNotFound
	}
	return nil
}

func (r *walletRepository) UpdateStatusTx(c context.Context, tx *gorm.DB, id string, status domain.WalletStatus) error {
	result := tx.WithContext(c).Model(&domain.Wallet{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrWalletNotFound
	}
	return nil
}
