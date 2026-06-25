package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"voca/domain"
	"voca/internal/logger"
)

func (u *WalletUsecase) TopUp(c context.Context, walletID string, req *domain.TopUpRequest) (*domain.TopUpResponse, error) {
	ctx, cancel := context.WithTimeout(c, u.timeout)
	defer cancel()

	if err := domain.ValidateAmount(req.Amount); err != nil {
		u.log.Warn("invalid top-up amount",
			logger.ToField("subroutine", "TopUp"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("amount", req.Amount),
			logger.ToField("error", err),
		)
		return nil, err
	}

	amount := domain.RoundAmount(req.Amount)

	if cached, ok := checkIdempotency[domain.TopUpResponse](ctx, u.idempotencyRepo, req.IdempotencyKey); ok {
		u.log.Info("idempotent top-up: returning cached response",
			logger.ToField("subroutine", "TopUp"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("idempotency_key", req.IdempotencyKey),
		)
		return &cached, nil
	}

	tx := u.db.WithContext(ctx).Begin()

	wallet, err := u.walletRepo.GetByIDForUpdate(ctx, tx, walletID)
	if err != nil {
		tx.Rollback()
		u.log.Error("failed to get wallet for update",
			logger.ToField("subroutine", "TopUp"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("error", err),
		)
		return nil, err
	}

	if wallet.Status != domain.WalletStatusActive {
		tx.Rollback()
		u.log.Warn("wallet is suspended, cannot top-up",
			logger.ToField("subroutine", "TopUp"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("status", wallet.Status),
		)
		return nil, domain.ErrWalletSuspended
	}

	newBalance := domain.Decimal{Decimal: wallet.Balance.Add(amount.Decimal)}

	if err := u.walletRepo.UpdateBalanceTx(ctx, tx, walletID, newBalance); err != nil {
		tx.Rollback()
		u.log.Error("failed to update wallet balance",
			logger.ToField("subroutine", "TopUp"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("new_balance", newBalance),
			logger.ToField("error", err),
		)
		return nil, err
	}

	entry := &domain.LedgerEntry{
		ID:        uuid.New().String(),
		WalletID:  walletID,
		EntryType: domain.LedgerEntryTypeTopUp,
		Amount:    amount,
		Currency:  wallet.Currency,
		CreatedAt: time.Now().UTC(),
	}

	if err := u.ledgerRepo.AppendTx(ctx, tx, entry); err != nil {
		tx.Rollback()
		u.log.Error("failed to append ledger entry",
			logger.ToField("subroutine", "TopUp"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("entry_type", entry.EntryType),
			logger.ToField("error", err),
		)
		return nil, err
	}

	resp := &domain.TopUpResponse{
		WalletID:    walletID,
		NewBalance:  newBalance,
		Currency:    wallet.Currency,
		LedgerEntry: *entry,
	}

	claimed, err := u.idempotencyRepo.SaveTx(ctx, tx, req.IdempotencyKey, resp)
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	if !claimed {
		tx.Rollback()
		if cached, ok := checkIdempotency[domain.TopUpResponse](ctx, u.idempotencyRepo, req.IdempotencyKey); ok {
			u.log.Info("idempotent top-up: returning cached response",
				logger.ToField("subroutine", "TopUp"),
				logger.ToField("wallet_id", walletID),
				logger.ToField("idempotency_key", req.IdempotencyKey),
			)
			return &cached, nil
		}
		u.log.Warn("idempotency key claimed but no response found",
			logger.ToField("subroutine", "TopUp"),
			logger.ToField("idempotency_key", req.IdempotencyKey),
		)
		return nil, domain.ErrDuplicateRequest
	}

	if err := tx.Commit().Error; err != nil {
		u.log.Error("failed to commit transaction",
			logger.ToField("subroutine", "TopUp"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("error", err),
		)
		return nil, err
	}

	u.log.Info("top-up completed successfully",
		logger.ToField("subroutine", "TopUp"),
		logger.ToField("wallet_id", walletID),
		logger.ToField("amount", amount),
		logger.ToField("new_balance", newBalance),
	)

	return resp, nil
}
