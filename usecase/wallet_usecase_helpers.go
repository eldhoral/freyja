package usecase

import (
	"context"

	"voca/repository"
)

func checkIdempotency[T any](ctx context.Context, repo *repository.IdempotencyRepository, key string) (T, bool) {
	var cached T
	if err := repo.GetResponse(ctx, key, &cached); err == nil {
		return cached, true
	}
	var zero T
	return zero, false
}
