package usecase

import (
	"context"

	"voca/domain"
	"voca/internal/logger"
)

func (u *WalletUsecase) SuspendWallet(c context.Context, walletID string) (*domain.SuspendWalletResponse, error) {
	ctx, cancel := context.WithTimeout(c, u.timeout)
	defer cancel()

	tx := u.db.WithContext(ctx).Begin()

	wallet, err := u.walletRepo.GetByIDForUpdate(ctx, tx, walletID)
	if err != nil {
		tx.Rollback()
		u.log.Error("failed to find wallet for suspension",
			logger.ToField("subroutine", "SuspendWallet"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("error", err),
		)
		return nil, err
	}

	if wallet.Status == domain.WalletStatusSuspended {
		tx.Rollback()
		u.log.Info("wallet already suspended",
			logger.ToField("subroutine", "SuspendWallet"),
			logger.ToField("wallet_id", walletID),
		)
		return &domain.SuspendWalletResponse{
			WalletID: walletID,
			Status:   domain.WalletStatusSuspended,
		}, nil
	}

	if err := u.walletRepo.UpdateStatusTx(ctx, tx, walletID, domain.WalletStatusSuspended); err != nil {
		tx.Rollback()
		u.log.Error("failed to suspend wallet",
			logger.ToField("subroutine", "SuspendWallet"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("error", err),
		)
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		u.log.Error("failed to commit suspend transaction",
			logger.ToField("subroutine", "SuspendWallet"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("error", err),
		)
		return nil, err
	}

	u.log.Info("wallet suspended successfully",
		logger.ToField("subroutine", "SuspendWallet"),
		logger.ToField("wallet_id", walletID),
	)

	return &domain.SuspendWalletResponse{
		WalletID: walletID,
		Status:   domain.WalletStatusSuspended,
	}, nil
}
