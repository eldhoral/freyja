package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"

	"voca/domain"
	"voca/repository"
)

func TestLedgerRepository_Append(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewLedgerRepository(db)

	entry := &domain.LedgerEntry{
		ID:        "le1",
		WalletID:  "w1",
		EntryType: domain.LedgerEntryTypeTopUp,
		Amount:    domain.NewDecimal(100),
		Currency:  "USD",
		CreatedAt: time.Now().UTC(),
	}

	err := repo.Append(context.Background(), entry)
	assert.NoError(t, err)

	err = repo.Append(context.Background(), entry)
	assert.Error(t, err)
}

func TestLedgerRepository_AppendTx(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewLedgerRepository(db)

	dummyWallet(db, "w1", "USD")

	t.Run("success", func(t *testing.T) {
		tx := db.Begin()

		entry := &domain.LedgerEntry{
			ID:        "le1",
			WalletID:  "w1",
			EntryType: domain.LedgerEntryTypeTopUp,
			Amount:    domain.NewDecimal(50),
			Currency:  "USD",
			CreatedAt: time.Now().UTC(),
		}

		err := repo.AppendTx(context.Background(), tx, entry)
		assert.NoError(t, err)

		tx.Commit()

		entries, _ := repo.GetByWalletID(context.Background(), "w1")
		assert.Len(t, entries, 1)
	})

	t.Run("rollback", func(t *testing.T) {
		tx := db.Begin()

		entry := &domain.LedgerEntry{
			ID:        "le2",
			WalletID:  "w1",
			EntryType: domain.LedgerEntryTypePayment,
			Amount:    domain.NewDecimal(10),
			Currency:  "USD",
			CreatedAt: time.Now().UTC(),
		}

		err := repo.AppendTx(context.Background(), tx, entry)
		assert.NoError(t, err)

		tx.Rollback()

		entries, _ := repo.GetByWalletID(context.Background(), "w1")
		assert.Len(t, entries, 1)
	})
}

func TestLedgerRepository_SumByWalletID(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewLedgerRepository(db)

	dummyWallet(db, "w1", "USD")
	dummyWallet(db, "w2", "USD")

	now := time.Now().UTC()
	repo.Append(context.Background(), &domain.LedgerEntry{ID: "a", WalletID: "w1", EntryType: domain.LedgerEntryTypeTopUp, Amount: domain.NewDecimal(100), Currency: "USD", CreatedAt: now})
	repo.Append(context.Background(), &domain.LedgerEntry{ID: "b", WalletID: "w1", EntryType: domain.LedgerEntryTypePayment, Amount: domain.NewDecimal(-30), Currency: "USD", CreatedAt: now})
	repo.Append(context.Background(), &domain.LedgerEntry{ID: "c", WalletID: "w2", EntryType: domain.LedgerEntryTypeTopUp, Amount: domain.NewDecimal(200), Currency: "USD", CreatedAt: now})

	t.Run("sum with entries", func(t *testing.T) {
		sum, err := repo.SumByWalletID(context.Background(), "w1")
		assert.NoError(t, err)
		assert.True(t, sum.Equal(domain.NewDecimal(70).Decimal))
	})

	t.Run("sum with no entries", func(t *testing.T) {
		sum, err := repo.SumByWalletID(context.Background(), "w3")
		assert.NoError(t, err)
		assert.True(t, sum.Equal(domain.ZeroDecimal().Decimal))
	})
}

func TestLedgerRepository_GetByWalletID(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewLedgerRepository(db)

	dummyWallet(db, "w1", "USD")

	now := time.Now().UTC()
	repo.Append(context.Background(), &domain.LedgerEntry{ID: "a", WalletID: "w1", EntryType: domain.LedgerEntryTypeTopUp, Amount: domain.NewDecimal(50), Currency: "USD", CreatedAt: now})
	repo.Append(context.Background(), &domain.LedgerEntry{ID: "b", WalletID: "w1", EntryType: domain.LedgerEntryTypePayment, Amount: domain.NewDecimal(-20), Currency: "USD", CreatedAt: now.Add(time.Second)})

	entries, err := repo.GetByWalletID(context.Background(), "w1")
	assert.NoError(t, err)
	assert.Len(t, entries, 2)
	assert.Equal(t, "b", entries[0].ID)
	assert.Equal(t, "a", entries[1].ID)
}

func TestLedgerRepository_GetByWalletID_Empty(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewLedgerRepository(db)

	entries, err := repo.GetByWalletID(context.Background(), "w1")
	assert.NoError(t, err)
	assert.Empty(t, entries)
}

func dummyWallet(db *gorm.DB, id, currency string) {
	db.Create(&domain.Wallet{
		ID:       id,
		OwnerID:  "owner-" + id,
		Currency: currency,
		Balance:  domain.ZeroDecimal(),
		Status:   domain.WalletStatusActive,
	})
}
