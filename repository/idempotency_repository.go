package repository

import (
	"context"
	"encoding/json"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type IdempotencyKey struct {
	Key       string          `gorm:"primaryKey;type:text"`
	Response  json.RawMessage `gorm:"type:jsonb;not null"`
	CreatedAt int64           `gorm:"autoCreateTime"`
}

func (IdempotencyKey) TableName() string {
	return "idempotency_keys"
}

type IdempotencyRepository struct {
	db *gorm.DB
}

func NewIdempotencyRepository(db *gorm.DB) *IdempotencyRepository {
	return &IdempotencyRepository{db: db}
}

func (r *IdempotencyRepository) Exists(ctx context.Context, key string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&IdempotencyKey{}).Where("key = ?", key).Count(&count).Error
	return count > 0, err
}

func (r *IdempotencyRepository) GetResponse(ctx context.Context, key string, dest any) error {
	var record IdempotencyKey
	err := r.db.WithContext(ctx).Where("key = ?", key).First(&record).Error
	if err != nil {
		return err
	}
	return json.Unmarshal(record.Response, dest)
}

func (r *IdempotencyRepository) Save(ctx context.Context, key string, response any) (bool, error) {
	data, err := json.Marshal(response)
	if err != nil {
		return false, err
	}

	record := IdempotencyKey{
		Key:      key,
		Response: data,
	}

	result := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&record)
	if result.Error != nil {
		return false, result.Error
	}

	return result.RowsAffected > 0, nil
}

func (r *IdempotencyRepository) SaveTx(ctx context.Context, tx *gorm.DB, key string, response any) (bool, error) {
	data, err := json.Marshal(response)
	if err != nil {
		return false, err
	}

	record := IdempotencyKey{
		Key:      key,
		Response: data,
	}

	result := tx.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&record)
	if result.Error != nil {
		return false, result.Error
	}

	return result.RowsAffected > 0, nil
}
