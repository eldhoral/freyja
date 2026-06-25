package usecase

import (
	"context"

	"github.com/google/uuid"

	"voca/domain"
	"voca/internal/logger"
)

func (u *WalletUsecase) CreateWallet(c context.Context, req *domain.CreateWalletRequest) (*domain.CreateWalletResponse, error) {
	ctx, cancel := context.WithTimeout(c, u.timeout)
	defer cancel()

	currency, err := domain.NormalizeCurrency(req.Currency)
	if err != nil {
		u.log.Error("failed to normalize currency",
			logger.ToField("subroutine", "CreateWallet"),
			logger.ToField("owner_id", req.OwnerID),
			logger.ToField("currency", req.Currency),
			logger.ToField("error", err),
		)
		return nil, domain.ErrInvalidCurrency
	}

	_, err = u.walletRepo.GetByOwnerAndCurrency(ctx, req.OwnerID, currency)
	if err == nil {
		u.log.Warn("wallet already exists for this currency",
			logger.ToField("subroutine", "CreateWallet"),
			logger.ToField("owner_id", req.OwnerID),
			logger.ToField("currency", currency),
		)
		return nil, domain.ErrWalletAlreadyExists
	}
	if err != domain.ErrWalletNotFound {
		u.log.Error("failed to check existing wallet",
			logger.ToField("subroutine", "CreateWallet"),
			logger.ToField("owner_id", req.OwnerID),
			logger.ToField("currency", currency),
			logger.ToField("error", err),
		)
		return nil, err
	}

	wallet := &domain.Wallet{
		ID:       uuid.New().String(),
		OwnerID:  req.OwnerID,
		Currency: currency,
		Balance:  domain.ZeroDecimal(),
		Status:   domain.WalletStatusActive,
	}

	if err := u.walletRepo.Create(ctx, wallet); err != nil {
		u.log.Error("failed to create wallet",
			logger.ToField("subroutine", "CreateWallet"),
			logger.ToField("owner_id", req.OwnerID),
			logger.ToField("currency", currency),
			logger.ToField("error", err),
		)
		return nil, err
	}

	u.log.Info("wallet created successfully",
		logger.ToField("subroutine", "CreateWallet"),
		logger.ToField("wallet_id", wallet.ID),
		logger.ToField("owner_id", wallet.OwnerID),
		logger.ToField("currency", wallet.Currency),
	)

	return &domain.CreateWalletResponse{
		ID:       wallet.ID,
		OwnerID:  wallet.OwnerID,
		Currency: wallet.Currency,
		Balance:  wallet.Balance,
		Status:   wallet.Status,
	}, nil
}
