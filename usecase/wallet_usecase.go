package usecase

import (
	"time"

	"gorm.io/gorm"

	"voca/domain"
	"voca/internal/logger"
	"voca/repository"
)

type WalletUsecase struct {
	walletRepo      domain.WalletRepository
	ledgerRepo      domain.LedgerRepository
	idempotencyRepo *repository.IdempotencyRepository
	db              *gorm.DB
	timeout         time.Duration
	log             *logger.Logger
}

func NewWalletUsecase(db *gorm.DB, walletRepo domain.WalletRepository, ledgerRepo domain.LedgerRepository, idempotencyRepo *repository.IdempotencyRepository, timeout time.Duration, log *logger.Logger) *WalletUsecase {
	return &WalletUsecase{
		walletRepo:      walletRepo,
		ledgerRepo:      ledgerRepo,
		idempotencyRepo: idempotencyRepo,
		db:              db,
		timeout:         timeout,
		log:             log,
	}
}
