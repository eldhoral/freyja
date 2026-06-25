package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"voca/domain"
	"voca/internal/logger"
)

func (u *WalletUsecase) Transfer(c context.Context, req *domain.TransferRequest) (*domain.TransferResponse, error) {
	ctx, cancel := context.WithTimeout(c, u.timeout)
	defer cancel()

	amount, cached, err := u.validateAndPrepareTransfer(ctx, req)
	if err != nil {
		return nil, err
	}
	if cached != nil {
		return cached, nil
	}

	tx := u.db.WithContext(ctx).Begin()

	fromWallet, toWallet, err := u.lockAndValidateWallets(ctx, tx, req, amount)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	fromNew, toNew, err := u.executeTransferUpdates(ctx, tx, fromWallet, toWallet, amount)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := u.recordTransferLedger(ctx, tx, fromWallet, toWallet, amount); err != nil {
		tx.Rollback()
		return nil, err
	}

	resp := &domain.TransferResponse{
		FromWalletID:   fromWallet.ID,
		ToWalletID:     toWallet.ID,
		Amount:         amount,
		Currency:       fromWallet.Currency,
		FromNewBalance: fromNew,
		ToNewBalance:   toNew,
	}

	claimed, err := u.idempotencyRepo.SaveTx(ctx, tx, req.IdempotencyKey, resp)
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	if !claimed {
		tx.Rollback()
		if cached, ok := checkIdempotency[domain.TransferResponse](ctx, u.idempotencyRepo, req.IdempotencyKey); ok {
			u.log.Info("idempotent transfer: returning cached response",
				logger.ToField("subroutine", "Transfer"),
				logger.ToField("idempotency_key", req.IdempotencyKey),
			)
			return &cached, nil
		}
		u.log.Warn("idempotency key claimed but no response found",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("idempotency_key", req.IdempotencyKey),
		)
		return nil, domain.ErrDuplicateRequest
	}

	if err := tx.Commit().Error; err != nil {
		u.log.Error("failed to commit transfer transaction",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("from_wallet_id", fromWallet.ID),
			logger.ToField("to_wallet_id", toWallet.ID),
			logger.ToField("error", err),
		)
		return nil, err
	}

	u.log.Info("transfer completed successfully",
		logger.ToField("subroutine", "Transfer"),
		logger.ToField("from_wallet_id", fromWallet.ID),
		logger.ToField("to_wallet_id", toWallet.ID),
		logger.ToField("amount", amount),
		logger.ToField("currency", fromWallet.Currency),
	)

	return resp, nil
}

func (u *WalletUsecase) validateAndPrepareTransfer(ctx context.Context, req *domain.TransferRequest) (domain.Decimal, *domain.TransferResponse, error) {
	if err := domain.ValidateAmount(req.Amount); err != nil {
		u.log.Warn("invalid transfer amount",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("from_wallet_id", req.FromWalletID),
			logger.ToField("to_wallet_id", req.ToWalletID),
			logger.ToField("amount", req.Amount),
			logger.ToField("error", err),
		)
		return domain.Decimal{}, nil, err
	}

	if cached, ok := checkIdempotency[domain.TransferResponse](ctx, u.idempotencyRepo, req.IdempotencyKey); ok {
		u.log.Info("idempotent transfer: returning cached response",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("idempotency_key", req.IdempotencyKey),
		)
		return domain.Decimal{}, &cached, nil
	}

	amount := domain.RoundAmount(req.Amount)

	if req.FromWalletID == req.ToWalletID {
		u.log.Warn("same wallet transfer rejected",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("wallet_id", req.FromWalletID),
		)
		return domain.Decimal{}, nil, domain.ErrSameWalletTransfer
	}

	return amount, nil, nil
}

func (u *WalletUsecase) lockAndValidateWallets(ctx context.Context, tx *gorm.DB, req *domain.TransferRequest, amount domain.Decimal) (domain.Wallet, domain.Wallet, error) {
	first, second := req.FromWalletID, req.ToWalletID
	if first > second {
		first, second = second, first
	}

	wallet1, err := u.walletRepo.GetByIDForUpdate(ctx, tx, first)
	if err != nil {
		u.log.Error("failed to lock first wallet",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("wallet_id", first),
			logger.ToField("error", err),
		)
		return domain.Wallet{}, domain.Wallet{}, err
	}
	wallet2, err := u.walletRepo.GetByIDForUpdate(ctx, tx, second)
	if err != nil {
		u.log.Error("failed to lock second wallet",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("wallet_id", second),
			logger.ToField("error", err),
		)
		return domain.Wallet{}, domain.Wallet{}, err
	}

	var fromWallet, toWallet domain.Wallet
	if first == req.FromWalletID {
		fromWallet, toWallet = wallet1, wallet2
	} else {
		fromWallet, toWallet = wallet2, wallet1
	}

	if err := validateWalletsForTransfer(fromWallet, toWallet, amount, u.log); err != nil {
		return domain.Wallet{}, domain.Wallet{}, err
	}

	return fromWallet, toWallet, nil
}

func validateWalletsForTransfer(from, to domain.Wallet, amount domain.Decimal, log *logger.Logger) error {
	if from.Status != domain.WalletStatusActive {
		log.Warn("source wallet is suspended",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("from_wallet_id", from.ID),
			logger.ToField("status", from.Status),
		)
		return domain.ErrWalletSuspended
	}
	if to.Status != domain.WalletStatusActive {
		log.Warn("target wallet is suspended",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("to_wallet_id", to.ID),
			logger.ToField("status", to.Status),
		)
		return domain.ErrWalletSuspended
	}
	if from.Currency != to.Currency {
		log.Warn("currency mismatch in transfer",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("from_currency", from.Currency),
			logger.ToField("to_currency", to.Currency),
		)
		return domain.ErrCurrencyMismatch
	}
	if from.Balance.LessThan(amount.Decimal) {
		log.Warn("insufficient balance for transfer",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("from_wallet_id", from.ID),
			logger.ToField("balance", from.Balance),
			logger.ToField("amount", amount),
		)
		return domain.ErrInsufficientBalance
	}
	return nil
}

func (u *WalletUsecase) executeTransferUpdates(ctx context.Context, tx *gorm.DB, fromWallet, toWallet domain.Wallet, amount domain.Decimal) (domain.Decimal, domain.Decimal, error) {
	fromNew := domain.Decimal{Decimal: fromWallet.Balance.Sub(amount.Decimal)}
	toNew := domain.Decimal{Decimal: toWallet.Balance.Add(amount.Decimal)}

	if err := u.walletRepo.UpdateBalanceTx(ctx, tx, fromWallet.ID, fromNew); err != nil {
		u.log.Error("failed to update source wallet balance",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("from_wallet_id", fromWallet.ID),
			logger.ToField("error", err),
		)
		return domain.Decimal{}, domain.Decimal{}, err
	}
	if err := u.walletRepo.UpdateBalanceTx(ctx, tx, toWallet.ID, toNew); err != nil {
		u.log.Error("failed to update target wallet balance",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("to_wallet_id", toWallet.ID),
			logger.ToField("error", err),
		)
		return domain.Decimal{}, domain.Decimal{}, err
	}

	return fromNew, toNew, nil
}

func (u *WalletUsecase) recordTransferLedger(ctx context.Context, tx *gorm.DB, fromWallet, toWallet domain.Wallet, amount domain.Decimal) error {
	now := time.Now().UTC()

	debitEntry := &domain.LedgerEntry{
		ID:              uuid.New().String(),
		WalletID:        fromWallet.ID,
		EntryType:       domain.LedgerEntryTypeTransfer,
		Amount:          domain.Decimal{Decimal: amount.Neg()},
		Currency:        fromWallet.Currency,
		RelatedWalletID: toWallet.ID,
		CreatedAt:       now,
	}
	creditEntry := &domain.LedgerEntry{
		ID:              uuid.New().String(),
		WalletID:        toWallet.ID,
		EntryType:       domain.LedgerEntryTypeTransfer,
		Amount:          amount,
		Currency:        toWallet.Currency,
		RelatedWalletID: fromWallet.ID,
		CreatedAt:       now,
	}

	if err := u.ledgerRepo.AppendTx(ctx, tx, debitEntry); err != nil {
		u.log.Error("failed to append debit ledger entry",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("wallet_id", fromWallet.ID),
			logger.ToField("error", err),
		)
		return err
	}
	if err := u.ledgerRepo.AppendTx(ctx, tx, creditEntry); err != nil {
		u.log.Error("failed to append credit ledger entry",
			logger.ToField("subroutine", "Transfer"),
			logger.ToField("wallet_id", toWallet.ID),
			logger.ToField("error", err),
		)
		return err
	}

	return nil
}
