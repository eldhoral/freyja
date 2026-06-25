package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"voca/domain"
	"voca/internal/logger"
)

func (u *WalletUsecase) Pay(c context.Context, walletID string, req *domain.PaymentRequest) (*domain.PaymentResponse, error) {
	ctx, cancel := context.WithTimeout(c, u.timeout)
	defer cancel()

	if err := domain.ValidateAmount(req.Amount); err != nil {
		u.log.Warn("invalid payment amount",
			logger.ToField("subroutine", "Pay"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("amount", req.Amount),
			logger.ToField("error", err),
		)
		return nil, err
	}

	amount := domain.RoundAmount(req.Amount)

	if cached, ok := checkIdempotency[domain.PaymentResponse](ctx, u.idempotencyRepo, req.IdempotencyKey); ok {
		u.log.Info("idempotent payment: returning cached response",
			logger.ToField("subroutine", "Pay"),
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
			logger.ToField("subroutine", "Pay"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("error", err),
		)
		return nil, err
	}

	if wallet.Status != domain.WalletStatusActive {
		tx.Rollback()
		u.log.Warn("wallet is suspended, cannot pay",
			logger.ToField("subroutine", "Pay"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("status", wallet.Status),
		)
		return nil, domain.ErrWalletSuspended
	}

	if wallet.Balance.LessThan(amount.Decimal) {
		tx.Rollback()
		u.log.Warn("insufficient balance for payment",
			logger.ToField("subroutine", "Pay"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("balance", wallet.Balance),
			logger.ToField("amount", amount),
		)
		return nil, domain.ErrInsufficientBalance
	}

	newBalance := domain.Decimal{Decimal: wallet.Balance.Sub(amount.Decimal)}

	if err := u.walletRepo.UpdateBalanceTx(ctx, tx, walletID, newBalance); err != nil {
		tx.Rollback()
		u.log.Error("failed to update wallet balance",
			logger.ToField("subroutine", "Pay"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("new_balance", newBalance),
			logger.ToField("error", err),
		)
		return nil, err
	}

	entry := &domain.LedgerEntry{
		ID:        uuid.New().String(),
		WalletID:  walletID,
		EntryType: domain.LedgerEntryTypePayment,
		Amount:    domain.Decimal{Decimal: amount.Neg()},
		Currency:  wallet.Currency,
		CreatedAt: time.Now().UTC(),
	}

	if err := u.ledgerRepo.AppendTx(ctx, tx, entry); err != nil {
		tx.Rollback()
		u.log.Error("failed to append ledger entry",
			logger.ToField("subroutine", "Pay"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("entry_type", entry.EntryType),
			logger.ToField("error", err),
		)
		return nil, err
	}

	resp := &domain.PaymentResponse{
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
		if cached, ok := checkIdempotency[domain.PaymentResponse](ctx, u.idempotencyRepo, req.IdempotencyKey); ok {
			u.log.Info("idempotent payment: returning cached response",
				logger.ToField("subroutine", "Pay"),
				logger.ToField("wallet_id", walletID),
				logger.ToField("idempotency_key", req.IdempotencyKey),
			)
			return &cached, nil
		}
		u.log.Warn("idempotency key claimed but no response found",
			logger.ToField("subroutine", "Pay"),
			logger.ToField("idempotency_key", req.IdempotencyKey),
		)
		return nil, domain.ErrDuplicateRequest
	}

	if err := tx.Commit().Error; err != nil {
		u.log.Error("failed to commit transaction",
			logger.ToField("subroutine", "Pay"),
			logger.ToField("wallet_id", walletID),
			logger.ToField("error", err),
		)
		return nil, err
	}

	u.log.Info("payment completed successfully",
		logger.ToField("subroutine", "Pay"),
		logger.ToField("wallet_id", walletID),
		logger.ToField("amount", amount),
		logger.ToField("new_balance", newBalance),
	)

	return resp, nil
}
