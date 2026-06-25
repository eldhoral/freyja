package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	tmock "github.com/stretchr/testify/mock"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"voca/domain"
	"voca/domain/mocks"
	"voca/internal/logger"
	"voca/repository"
	"voca/usecase"
)

var testLogger = logger.New()

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)
	err = db.AutoMigrate(&repository.IdempotencyKey{})
	assert.NoError(t, err)
	return db
}

func setupUsecase(t *testing.T, db *gorm.DB) (*usecase.WalletUsecase, *mocks.WalletRepository, *mocks.LedgerRepository) {
	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	idempotencyRepo := repository.NewIdempotencyRepository(db)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*2, testLogger)
	return uc, walletRepo, ledgerRepo
}

func decMatcher(expected domain.Decimal) func(domain.Decimal) bool {
	return func(actual domain.Decimal) bool {
		return actual.Equal(expected.Decimal)
	}
}

func TestCreateWallet(t *testing.T) {
	db := setupTestDB(t)

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, repository.NewIdempotencyRepository(db), time.Second*2, testLogger)

	t.Run("success", func(t *testing.T) {
		req := &domain.CreateWalletRequest{
			OwnerID:  "user1",
			Currency: "USD",
		}

		walletRepo.On("GetByOwnerAndCurrency", tmock.Anything, "user1", "USD").
			Return(domain.Wallet{}, domain.ErrWalletNotFound).Once()

		walletRepo.On("Create", tmock.Anything, tmock.MatchedBy(func(w *domain.Wallet) bool {
			return w.OwnerID == "user1" && w.Currency == "USD" && w.Status == domain.WalletStatusActive
		})).Return(nil).Once()

		resp, err := uc.CreateWallet(context.Background(), req)

		assert.NoError(t, err)
		assert.Equal(t, "user1", resp.OwnerID)
		assert.Equal(t, "USD", resp.Currency)
		assert.Equal(t, domain.WalletStatusActive, resp.Status)
		assert.True(t, resp.Balance.Equal(domain.ZeroDecimal().Decimal))
		walletRepo.AssertExpectations(t)
	})

	t.Run("duplicate wallet", func(t *testing.T) {
		req := &domain.CreateWalletRequest{
			OwnerID:  "user1",
			Currency: "USD",
		}

		walletRepo.On("GetByOwnerAndCurrency", tmock.Anything, "user1", "USD").
			Return(domain.Wallet{ID: "existing"}, nil).Once()

		_, err := uc.CreateWallet(context.Background(), req)

		assert.ErrorIs(t, err, domain.ErrWalletAlreadyExists)
		walletRepo.AssertExpectations(t)
	})

	t.Run("invalid currency", func(t *testing.T) {
		req := &domain.CreateWalletRequest{
			OwnerID:  "user1",
			Currency: "XY",
		}

		_, err := uc.CreateWallet(context.Background(), req)

		assert.ErrorIs(t, err, domain.ErrInvalidCurrency)
	})
}

func TestTopUp(t *testing.T) {
	db := setupTestDB(t)

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, repository.NewIdempotencyRepository(db), time.Second*2, testLogger)

	walletID := "wallet-1"

	t.Run("success", func(t *testing.T) {
		req := &domain.TopUpRequest{Amount: domain.NewDecimal(100.5), IdempotencyKey: "topup-1"}

		wallet := domain.Wallet{
			ID:       walletID,
			OwnerID:  "user1",
			Currency: "USD",
			Balance:  domain.NewDecimal(50),
			Status:   domain.WalletStatusActive,
		}

		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Once()
		walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, walletID, tmock.MatchedBy(decMatcher(domain.NewDecimal(150.5)))).Return(nil).Once()
		ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.MatchedBy(func(e *domain.LedgerEntry) bool {
			return e.WalletID == walletID && e.EntryType == domain.LedgerEntryTypeTopUp && e.Amount.Equal(domain.NewDecimal(100.5).Decimal)
		})).Return(nil).Once()

		resp, err := uc.TopUp(context.Background(), walletID, req)

		assert.NoError(t, err)
		assert.True(t, resp.NewBalance.Equal(domain.NewDecimal(150.5).Decimal))
		assert.Equal(t, "USD", resp.Currency)
		walletRepo.AssertExpectations(t)
		ledgerRepo.AssertExpectations(t)
	})

	t.Run("suspended wallet", func(t *testing.T) {
		req := &domain.TopUpRequest{Amount: domain.NewDecimal(100), IdempotencyKey: "topup-2"}

		wallet := domain.Wallet{
			ID:       walletID,
			Currency: "USD",
			Balance:  domain.NewDecimal(50),
			Status:   domain.WalletStatusSuspended,
		}

		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Once()

		_, err := uc.TopUp(context.Background(), walletID, req)

		assert.ErrorIs(t, err, domain.ErrWalletSuspended)
		walletRepo.AssertExpectations(t)
	})

	t.Run("zero amount rejected", func(t *testing.T) {
		req := &domain.TopUpRequest{Amount: domain.ZeroDecimal(), IdempotencyKey: "topup-3"}

		_, err := uc.TopUp(context.Background(), walletID, req)

		assert.ErrorIs(t, err, domain.ErrInvalidAmount)
	})

	t.Run("negative amount rejected", func(t *testing.T) {
		req := &domain.TopUpRequest{Amount: domain.NewDecimal(-10), IdempotencyKey: "topup-4"}

		_, err := uc.TopUp(context.Background(), walletID, req)

		assert.ErrorIs(t, err, domain.ErrInvalidAmount)
	})

	t.Run("amount below min unit rejected", func(t *testing.T) {
		req := &domain.TopUpRequest{Amount: domain.NewDecimal(0.001), IdempotencyKey: "topup-5"}

		_, err := uc.TopUp(context.Background(), walletID, req)

		assert.ErrorIs(t, err, domain.ErrAmountTooSmall)
	})

	t.Run("decimal rounding", func(t *testing.T) {
		req := &domain.TopUpRequest{Amount: domain.NewDecimal(12.345), IdempotencyKey: "topup-6"}

		wallet := domain.Wallet{
			ID:       walletID,
			Currency: "USD",
			Balance:  domain.ZeroDecimal(),
			Status:   domain.WalletStatusActive,
		}

		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Once()
		walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, walletID, tmock.MatchedBy(decMatcher(domain.NewDecimal(12.35)))).Return(nil).Once()
		ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.Anything).Return(nil).Once()

		resp, err := uc.TopUp(context.Background(), walletID, req)

		assert.NoError(t, err)
		assert.True(t, resp.NewBalance.Equal(domain.NewDecimal(12.35).Decimal))
		walletRepo.AssertExpectations(t)
	})
}

func TestPay(t *testing.T) {
	db := setupTestDB(t)

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, repository.NewIdempotencyRepository(db), time.Second*2, testLogger)

	walletID := "wallet-1"

	t.Run("success", func(t *testing.T) {
		req := &domain.PaymentRequest{Amount: domain.NewDecimal(30), IdempotencyKey: "pay-1"}

		wallet := domain.Wallet{
			ID:       walletID,
			Currency: "USD",
			Balance:  domain.NewDecimal(100),
			Status:   domain.WalletStatusActive,
		}

		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Once()
		walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, walletID, tmock.MatchedBy(decMatcher(domain.NewDecimal(70)))).Return(nil).Once()
		ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.MatchedBy(func(e *domain.LedgerEntry) bool {
			return e.EntryType == domain.LedgerEntryTypePayment && e.Amount.Equal(domain.NewDecimal(-30).Decimal)
		})).Return(nil).Once()

		resp, err := uc.Pay(context.Background(), walletID, req)

		assert.NoError(t, err)
		assert.True(t, resp.NewBalance.Equal(domain.NewDecimal(70).Decimal))
		walletRepo.AssertExpectations(t)
	})

	t.Run("insufficient balance", func(t *testing.T) {
		req := &domain.PaymentRequest{Amount: domain.NewDecimal(200), IdempotencyKey: "pay-2"}

		wallet := domain.Wallet{
			ID:       walletID,
			Currency: "USD",
			Balance:  domain.NewDecimal(100),
			Status:   domain.WalletStatusActive,
		}

		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Once()

		_, err := uc.Pay(context.Background(), walletID, req)

		assert.ErrorIs(t, err, domain.ErrInsufficientBalance)
		walletRepo.AssertExpectations(t)
	})

	t.Run("suspended wallet", func(t *testing.T) {
		req := &domain.PaymentRequest{Amount: domain.NewDecimal(10), IdempotencyKey: "pay-3"}

		wallet := domain.Wallet{
			ID:       walletID,
			Currency: "USD",
			Balance:  domain.NewDecimal(100),
			Status:   domain.WalletStatusSuspended,
		}

		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Once()

		_, err := uc.Pay(context.Background(), walletID, req)

		assert.ErrorIs(t, err, domain.ErrWalletSuspended)
		walletRepo.AssertExpectations(t)
	})
}

func TestTransfer(t *testing.T) {
	db := setupTestDB(t)

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, repository.NewIdempotencyRepository(db), time.Second*2, testLogger)

	fromID := "wallet-from"
	toID := "wallet-to"

	t.Run("success", func(t *testing.T) {
		req := &domain.TransferRequest{
			FromWalletID:   fromID,
			ToWalletID:     toID,
			Amount:         domain.NewDecimal(50),
			IdempotencyKey: "transfer-1",
		}

		fromWallet := domain.Wallet{
			ID:       fromID,
			OwnerID:  "user1",
			Currency: "USD",
			Balance:  domain.NewDecimal(100),
			Status:   domain.WalletStatusActive,
		}
		toWallet := domain.Wallet{
			ID:       toID,
			OwnerID:  "user2",
			Currency: "USD",
			Balance:  domain.NewDecimal(20),
			Status:   domain.WalletStatusActive,
		}

		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, fromID).Return(fromWallet, nil).Once()
		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, toID).Return(toWallet, nil).Once()
		walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, fromID, tmock.MatchedBy(decMatcher(domain.NewDecimal(50)))).Return(nil).Once()
		walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, toID, tmock.MatchedBy(decMatcher(domain.NewDecimal(70)))).Return(nil).Once()
		ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.MatchedBy(func(e *domain.LedgerEntry) bool {
			return e.WalletID == fromID && e.Amount.Equal(domain.NewDecimal(-50).Decimal)
		})).Return(nil).Once()
		ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.MatchedBy(func(e *domain.LedgerEntry) bool {
			return e.WalletID == toID && e.Amount.Equal(domain.NewDecimal(50).Decimal)
		})).Return(nil).Once()

		resp, err := uc.Transfer(context.Background(), req)

		assert.NoError(t, err)
		assert.True(t, resp.FromNewBalance.Equal(domain.NewDecimal(50).Decimal))
		assert.True(t, resp.ToNewBalance.Equal(domain.NewDecimal(70).Decimal))
		assert.Equal(t, "USD", resp.Currency)
		walletRepo.AssertExpectations(t)
		ledgerRepo.AssertExpectations(t)
	})

	t.Run("currency mismatch", func(t *testing.T) {
		req := &domain.TransferRequest{
			FromWalletID:   fromID,
			ToWalletID:     toID,
			Amount:         domain.NewDecimal(50),
			IdempotencyKey: "transfer-2",
		}

		fromWallet := domain.Wallet{
			ID:       fromID,
			Currency: "USD",
			Balance:  domain.NewDecimal(100),
			Status:   domain.WalletStatusActive,
		}
		toWallet := domain.Wallet{
			ID:       toID,
			Currency: "EUR",
			Balance:  domain.NewDecimal(20),
			Status:   domain.WalletStatusActive,
		}

		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, fromID).Return(fromWallet, nil).Once()
		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, toID).Return(toWallet, nil).Once()

		_, err := uc.Transfer(context.Background(), req)

		assert.ErrorIs(t, err, domain.ErrCurrencyMismatch)
		walletRepo.AssertExpectations(t)
	})

	t.Run("same wallet rejected", func(t *testing.T) {
		req := &domain.TransferRequest{
			FromWalletID:   fromID,
			ToWalletID:     fromID,
			Amount:         domain.NewDecimal(50),
			IdempotencyKey: "transfer-3",
		}

		_, err := uc.Transfer(context.Background(), req)

		assert.ErrorIs(t, err, domain.ErrSameWalletTransfer)
	})

	t.Run("insufficient balance", func(t *testing.T) {
		req := &domain.TransferRequest{
			FromWalletID:   fromID,
			ToWalletID:     toID,
			Amount:         domain.NewDecimal(200),
			IdempotencyKey: "transfer-4",
		}

		fromWallet := domain.Wallet{
			ID:       fromID,
			Currency: "USD",
			Balance:  domain.NewDecimal(100),
			Status:   domain.WalletStatusActive,
		}
		toWallet := domain.Wallet{
			ID:       toID,
			Currency: "USD",
			Balance:  domain.NewDecimal(20),
			Status:   domain.WalletStatusActive,
		}

		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, fromID).Return(fromWallet, nil).Once()
		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, toID).Return(toWallet, nil).Once()

		_, err := uc.Transfer(context.Background(), req)

		assert.ErrorIs(t, err, domain.ErrInsufficientBalance)
		walletRepo.AssertExpectations(t)
	})
}

func TestSuspendWallet(t *testing.T) {
	db := setupTestDB(t)

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, repository.NewIdempotencyRepository(db), time.Second*2, testLogger)

	walletID := "wallet-1"

	t.Run("success", func(t *testing.T) {
		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(domain.Wallet{ID: walletID, Status: domain.WalletStatusActive}, nil).Once()
		walletRepo.On("UpdateStatusTx", tmock.Anything, tmock.Anything, walletID, domain.WalletStatusSuspended).Return(nil).Once()

		resp, err := uc.SuspendWallet(context.Background(), walletID)

		assert.NoError(t, err)
		assert.Equal(t, domain.WalletStatusSuspended, resp.Status)
		walletRepo.AssertExpectations(t)
	})

	t.Run("already suspended is idempotent", func(t *testing.T) {
		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(domain.Wallet{ID: walletID, Status: domain.WalletStatusSuspended}, nil).Once()

		resp, err := uc.SuspendWallet(context.Background(), walletID)

		assert.NoError(t, err)
		assert.Equal(t, domain.WalletStatusSuspended, resp.Status)
		walletRepo.AssertExpectations(t)
	})

	t.Run("wallet not found", func(t *testing.T) {
		walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(domain.Wallet{}, domain.ErrWalletNotFound).Once()

		_, err := uc.SuspendWallet(context.Background(), walletID)

		assert.ErrorIs(t, err, domain.ErrWalletNotFound)
		walletRepo.AssertExpectations(t)
	})
}

func TestGetWallet(t *testing.T) {
	db := setupTestDB(t)

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, repository.NewIdempotencyRepository(db), time.Second*2, testLogger)

	walletID := "wallet-1"

	t.Run("success", func(t *testing.T) {
		wallet := domain.Wallet{
			ID:       walletID,
			OwnerID:  "user1",
			Currency: "USD",
			Balance:  domain.NewDecimal(150.5),
			Status:   domain.WalletStatusActive,
		}

		walletRepo.On("GetByID", tmock.Anything, walletID).Return(wallet, nil).Once()
		ledgerRepo.On("SumByWalletID", tmock.Anything, walletID).Return(domain.NewDecimal(150.5), nil).Once()

		resp, err := uc.GetWallet(context.Background(), walletID)

		assert.NoError(t, err)
		assert.Equal(t, "user1", resp.OwnerID)
		assert.Equal(t, "USD", resp.Currency)
		assert.True(t, resp.Balance.Equal(domain.NewDecimal(150.5).Decimal))
		assert.Equal(t, domain.WalletStatusActive, resp.Status)
		walletRepo.AssertExpectations(t)
		ledgerRepo.AssertExpectations(t)
	})

	t.Run("ledger mismatch logged but still returns wallet", func(t *testing.T) {
		wallet := domain.Wallet{
			ID:       walletID,
			OwnerID:  "user1",
			Currency: "USD",
			Balance:  domain.NewDecimal(150.5),
			Status:   domain.WalletStatusActive,
		}

		walletRepo.On("GetByID", tmock.Anything, walletID).Return(wallet, nil).Once()
		ledgerRepo.On("SumByWalletID", tmock.Anything, walletID).Return(domain.NewDecimal(100.0), nil).Once()

		resp, err := uc.GetWallet(context.Background(), walletID)

		assert.NoError(t, err)
		assert.True(t, resp.Balance.Equal(domain.NewDecimal(150.5).Decimal))
		walletRepo.AssertExpectations(t)
		ledgerRepo.AssertExpectations(t)
	})
}
