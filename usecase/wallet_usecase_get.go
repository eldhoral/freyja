package usecase

import (
	"context"

	"voca/domain"
	"voca/internal/logger"
)

func (u *WalletUsecase) GetWallet(c context.Context, walletID string) (*domain.GetWalletResponse, error) {
	ctx, cancel := context.WithTimeout(c, u.timeout)
	defer cancel()

	wallet, err := u.walletRepo.GetByID(ctx, walletID)
	if err != nil {
		u.log.Error("failed to get wallet",
			logger.ToField("subroutine", "GetWallet"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("error", err),
		)
		return nil, err
	}

	ledgerSum, err := u.ledgerRepo.SumByWalletID(ctx, walletID)
	if err != nil {
		u.log.Error("failed to verify ledger consistency",
			logger.ToField("subroutine", "GetWallet"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("error", err),
		)
	} else if !wallet.Balance.Equal(ledgerSum.Decimal) {
		u.log.Error("ledger balance mismatch detected",
			logger.ToField("subroutine", "GetWallet"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("wallet_balance", wallet.Balance),
			logger.ToField("ledger_sum", ledgerSum),
		)
	}

	return &domain.GetWalletResponse{
		ID:       wallet.ID,
		OwnerID:  wallet.OwnerID,
		Currency: wallet.Currency,
		Balance:  wallet.Balance,
		Status:   wallet.Status,
	}, nil
}
