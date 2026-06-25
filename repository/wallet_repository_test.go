package repository_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"voca/domain"
	"voca/repository"
)

func setupRepoDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)

	err = db.AutoMigrate(&domain.Wallet{}, &domain.LedgerEntry{}, &repository.IdempotencyKey{})
	assert.NoError(t, err)

	return db
}

func TestWalletRepository_Create(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewWalletRepository(db)

	wallet := &domain.Wallet{
		ID:       "w1",
		OwnerID:  "user1",
		Currency: "USD",
		Balance:  domain.ZeroDecimal(),
		Status:   domain.WalletStatusActive,
	}

	err := repo.Create(context.Background(), wallet)
	assert.NoError(t, err)

	t.Run("duplicate id returns ErrWalletAlreadyExists", func(t *testing.T) {
		err := repo.Create(context.Background(), wallet)
		assert.ErrorIs(t, err, domain.ErrWalletAlreadyExists)
	})

	t.Run("duplicate owner+currency returns ErrWalletAlreadyExists", func(t *testing.T) {
		dup := &domain.Wallet{
			ID:       "w2",
			OwnerID:  "user1",
			Currency: "USD",
			Balance:  domain.ZeroDecimal(),
			Status:   domain.WalletStatusActive,
		}
		err := repo.Create(context.Background(), dup)
		assert.ErrorIs(t, err, domain.ErrWalletAlreadyExists)
	})
}

func TestWalletRepository_GetByID(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewWalletRepository(db)

	wallet := &domain.Wallet{
		ID:       "w1",
		OwnerID:  "user1",
		Currency: "USD",
		Balance:  domain.NewDecimal(100),
		Status:   domain.WalletStatusActive,
	}
	repo.Create(context.Background(), wallet)

	t.Run("found", func(t *testing.T) {
		w, err := repo.GetByID(context.Background(), "w1")
		assert.NoError(t, err)
		assert.Equal(t, "user1", w.OwnerID)
		assert.True(t, w.Balance.Equal(domain.NewDecimal(100).Decimal))
	})

	t.Run("not found", func(t *testing.T) {
		_, err := repo.GetByID(context.Background(), "nonexistent")
		assert.ErrorIs(t, err, domain.ErrWalletNotFound)
	})
}

func TestWalletRepository_GetByOwnerAndCurrency(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewWalletRepository(db)

	repo.Create(context.Background(), &domain.Wallet{
		ID: "w1", OwnerID: "user1", Currency: "USD", Balance: domain.NewDecimal(50), Status: domain.WalletStatusActive,
	})

	t.Run("found", func(t *testing.T) {
		w, err := repo.GetByOwnerAndCurrency(context.Background(), "user1", "USD")
		assert.NoError(t, err)
		assert.Equal(t, "w1", w.ID)
	})

	t.Run("wrong currency", func(t *testing.T) {
		_, err := repo.GetByOwnerAndCurrency(context.Background(), "user1", "EUR")
		assert.ErrorIs(t, err, domain.ErrWalletNotFound)
	})

	t.Run("wrong owner", func(t *testing.T) {
		_, err := repo.GetByOwnerAndCurrency(context.Background(), "user2", "USD")
		assert.ErrorIs(t, err, domain.ErrWalletNotFound)
	})
}

func TestWalletRepository_UpdateBalance(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewWalletRepository(db)

	repo.Create(context.Background(), &domain.Wallet{
		ID: "w1", OwnerID: "user1", Currency: "USD", Balance: domain.NewDecimal(100), Status: domain.WalletStatusActive,
	})

	t.Run("success", func(t *testing.T) {
		err := repo.UpdateBalance(context.Background(), "w1", domain.NewDecimal(200))
		assert.NoError(t, err)

		w, _ := repo.GetByID(context.Background(), "w1")
		assert.True(t, w.Balance.Equal(domain.NewDecimal(200).Decimal))
	})

	t.Run("not found", func(t *testing.T) {
		err := repo.UpdateBalance(context.Background(), "nonexistent", domain.NewDecimal(100))
		assert.ErrorIs(t, err, domain.ErrWalletNotFound)
	})
}

func TestWalletRepository_UpdateStatus(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewWalletRepository(db)

	repo.Create(context.Background(), &domain.Wallet{
		ID: "w1", OwnerID: "user1", Currency: "USD", Balance: domain.ZeroDecimal(), Status: domain.WalletStatusActive,
	})

	t.Run("suspend", func(t *testing.T) {
		err := repo.UpdateStatus(context.Background(), "w1", domain.WalletStatusSuspended)
		assert.NoError(t, err)

		w, _ := repo.GetByID(context.Background(), "w1")
		assert.Equal(t, domain.WalletStatusSuspended, w.Status)
	})

	t.Run("not found", func(t *testing.T) {
		err := repo.UpdateStatus(context.Background(), "nonexistent", domain.WalletStatusSuspended)
		assert.ErrorIs(t, err, domain.ErrWalletNotFound)
	})
}

func TestWalletRepository_GetByIDForUpdate(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewWalletRepository(db)

	repo.Create(context.Background(), &domain.Wallet{
		ID: "w1", OwnerID: "user1", Currency: "USD", Balance: domain.NewDecimal(100), Status: domain.WalletStatusActive,
	})

	t.Run("found", func(t *testing.T) {
		tx := db.Begin()
		w, err := repo.GetByIDForUpdate(context.Background(), tx, "w1")
		assert.NoError(t, err)
		assert.Equal(t, "w1", w.ID)
		tx.Commit()
	})

	t.Run("not found", func(t *testing.T) {
		tx := db.Begin()
		_, err := repo.GetByIDForUpdate(context.Background(), tx, "nonexistent")
		assert.ErrorIs(t, err, domain.ErrWalletNotFound)
		tx.Rollback()
	})
}

func TestWalletRepository_UpdateBalanceTx(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewWalletRepository(db)

	repo.Create(context.Background(), &domain.Wallet{
		ID: "w1", OwnerID: "user1", Currency: "USD", Balance: domain.NewDecimal(100), Status: domain.WalletStatusActive,
	})

	t.Run("success", func(t *testing.T) {
		tx := db.Begin()
		err := repo.UpdateBalanceTx(context.Background(), tx, "w1", domain.NewDecimal(300))
		assert.NoError(t, err)
		tx.Commit()

		w, _ := repo.GetByID(context.Background(), "w1")
		assert.True(t, w.Balance.Equal(domain.NewDecimal(300).Decimal))
	})

	t.Run("not found", func(t *testing.T) {
		tx := db.Begin()
		err := repo.UpdateBalanceTx(context.Background(), tx, "nonexistent", domain.NewDecimal(100))
		assert.ErrorIs(t, err, domain.ErrWalletNotFound)
		tx.Rollback()
	})
}
