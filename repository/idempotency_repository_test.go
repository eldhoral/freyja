package repository_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"

	"voca/domain"
	"voca/repository"
)

func TestIdempotencyRepository_SaveAndExists(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewIdempotencyRepository(db)

	t.Run("save new key", func(t *testing.T) {
		saved, err := repo.Save(context.Background(), "key-1", map[string]string{"status": "ok"})
		assert.NoError(t, err)
		assert.True(t, saved)
	})

	t.Run("save duplicate key", func(t *testing.T) {
		saved, err := repo.Save(context.Background(), "key-1", map[string]string{"status": "duplicate"})
		assert.NoError(t, err)
		assert.False(t, saved)
	})

	t.Run("exists", func(t *testing.T) {
		exists, err := repo.Exists(context.Background(), "key-1")
		assert.NoError(t, err)
		assert.True(t, exists)
	})

	t.Run("not exists", func(t *testing.T) {
		exists, err := repo.Exists(context.Background(), "key-2")
		assert.NoError(t, err)
		assert.False(t, exists)
	})
}

func TestIdempotencyRepository_GetResponse(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewIdempotencyRepository(db)

	type testResp struct {
		Status  string         `json:"status"`
		Balance domain.Decimal `json:"balance"`
	}

	original := testResp{Status: "ok", Balance: domain.NewDecimal(150)}
	repo.Save(context.Background(), "key-resp", original)

	var cached testResp
	err := repo.GetResponse(context.Background(), "key-resp", &cached)
	assert.NoError(t, err)
	assert.Equal(t, "ok", cached.Status)
	assert.True(t, cached.Balance.Equal(domain.NewDecimal(150).Decimal))
}

func TestIdempotencyRepository_GetResponse_NotFound(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewIdempotencyRepository(db)

	var cached map[string]string
	err := repo.GetResponse(context.Background(), "nonexistent", &cached)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestIdempotencyRepository_SaveTx(t *testing.T) {
	db := setupRepoDB(t)
	repo := repository.NewIdempotencyRepository(db)

	t.Run("save in transaction", func(t *testing.T) {
		tx := db.Begin()

		saved, err := repo.SaveTx(context.Background(), tx, "tx-key", map[string]int{"count": 42})
		assert.NoError(t, err)
		assert.True(t, saved)

		tx.Commit()

		exists, _ := repo.Exists(context.Background(), "tx-key")
		assert.True(t, exists)
	})

	t.Run("save in rolled back transaction", func(t *testing.T) {
		tx := db.Begin()

		saved, err := repo.SaveTx(context.Background(), tx, "tx-key-2", map[string]int{"count": 99})
		assert.NoError(t, err)
		assert.True(t, saved)

		tx.Rollback()

		exists, _ := repo.Exists(context.Background(), "tx-key-2")
		assert.False(t, exists)
	})
}
