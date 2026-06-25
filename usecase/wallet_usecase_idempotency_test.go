package usecase_test

import (
	"context"
	"sync"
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

func setupTestDBWithIdempotency(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	assert.NoError(t, err)
	err = db.AutoMigrate(&repository.IdempotencyKey{})
	assert.NoError(t, err)
	return db
}

func TestTopUp_IdempotencyConcurrent(t *testing.T) {
	db := setupTestDBWithIdempotency(t)
	idempotencyRepo := repository.NewIdempotencyRepository(db)

	walletID := "wallet-1"
	idempotencyKey := "idem-123"
	wallet := domain.Wallet{
		ID:       walletID,
		OwnerID:  "user1",
		Currency: "USD",
		Balance:  domain.NewDecimal(100),
		Status:   domain.WalletStatusActive,
	}

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Once()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, walletID, tmock.Anything).Return(nil).Once()
	ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.Anything).Return(nil).Once()

	resp1, err := uc.TopUp(context.Background(), walletID, &domain.TopUpRequest{
		Amount:         domain.NewDecimal(50),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp1.NewBalance.Equal(domain.NewDecimal(150).Decimal))

	var wg sync.WaitGroup
	gate := make(chan struct{})
	results := make(chan *domain.TopUpResponse, 2)
	errors := make(chan error, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			walletRepo := new(mocks.WalletRepository)
			ledgerRepo := new(mocks.LedgerRepository)
			uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

			<-gate

			resp, err := uc.TopUp(context.Background(), walletID, &domain.TopUpRequest{
				Amount:         domain.NewDecimal(50),
				IdempotencyKey: idempotencyKey,
			})

			if err != nil {
				errors <- err
			} else {
				results <- resp
			}
		}()
	}

	close(gate)
	wg.Wait()
	close(results)
	close(errors)

	successCount := 0
	for resp := range results {
		successCount++
		assert.True(t, resp.NewBalance.Equal(domain.NewDecimal(150).Decimal))
		assert.Equal(t, walletID, resp.WalletID)
	}
	for err := range errors {
		assert.NoError(t, err, "unexpected error: %v", err)
	}

	assert.Equal(t, 2, successCount, "both requests should return the cached response")

	walletRepo.AssertExpectations(t)
	ledgerRepo.AssertExpectations(t)
}

func TestPay_IdempotencyConcurrent(t *testing.T) {
	db := setupTestDBWithIdempotency(t)
	idempotencyRepo := repository.NewIdempotencyRepository(db)

	walletID := "wallet-1"
	idempotencyKey := "idem-pay-456"
	wallet := domain.Wallet{
		ID:       walletID,
		OwnerID:  "user1",
		Currency: "USD",
		Balance:  domain.NewDecimal(100),
		Status:   domain.WalletStatusActive,
	}

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Once()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, walletID, tmock.Anything).Return(nil).Once()
	ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.Anything).Return(nil).Once()

	resp1, err := uc.Pay(context.Background(), walletID, &domain.PaymentRequest{
		Amount:         domain.NewDecimal(30),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp1.NewBalance.Equal(domain.NewDecimal(70).Decimal))

	var wg sync.WaitGroup
	gate := make(chan struct{})
	results := make(chan *domain.PaymentResponse, 2)
	errors := make(chan error, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			walletRepo := new(mocks.WalletRepository)
			ledgerRepo := new(mocks.LedgerRepository)
			uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

			<-gate

			resp, err := uc.Pay(context.Background(), walletID, &domain.PaymentRequest{
				Amount:         domain.NewDecimal(30),
				IdempotencyKey: idempotencyKey,
			})

			if err != nil {
				errors <- err
			} else {
				results <- resp
			}
		}()
	}

	close(gate)
	wg.Wait()
	close(results)
	close(errors)

	successCount := 0
	for resp := range results {
		successCount++
		assert.True(t, resp.NewBalance.Equal(domain.NewDecimal(70).Decimal))
	}
	for err := range errors {
		assert.NoError(t, err, "unexpected error: %v", err)
	}

	assert.Equal(t, 2, successCount, "both requests should return the cached response")

	walletRepo.AssertExpectations(t)
	ledgerRepo.AssertExpectations(t)
}

func TestTransfer_IdempotencyConcurrent(t *testing.T) {
	db := setupTestDBWithIdempotency(t)
	idempotencyRepo := repository.NewIdempotencyRepository(db)

	fromID := "wallet-from"
	toID := "wallet-to"
	idempotencyKey := "idem-transfer-789"

	fromWallet := domain.Wallet{
		ID:       fromID,
		OwnerID:  "user1",
		Currency: "USD",
		Balance:  domain.NewDecimal(200),
		Status:   domain.WalletStatusActive,
	}
	toWallet := domain.Wallet{
		ID:       toID,
		OwnerID:  "user2",
		Currency: "USD",
		Balance:  domain.NewDecimal(50),
		Status:   domain.WalletStatusActive,
	}

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, fromID).Return(fromWallet, nil).Once()
	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, toID).Return(toWallet, nil).Once()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, fromID, tmock.Anything).Return(nil).Once()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, toID, tmock.Anything).Return(nil).Once()
	ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.Anything).Return(nil).Twice()

	resp1, err := uc.Transfer(context.Background(), &domain.TransferRequest{
		FromWalletID:   fromID,
		ToWalletID:     toID,
		Amount:         domain.NewDecimal(100),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp1.FromNewBalance.Equal(domain.NewDecimal(100).Decimal))
	assert.True(t, resp1.ToNewBalance.Equal(domain.NewDecimal(150).Decimal))

	var wg sync.WaitGroup
	gate := make(chan struct{})
	results := make(chan *domain.TransferResponse, 2)
	errors := make(chan error, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			walletRepo := new(mocks.WalletRepository)
			ledgerRepo := new(mocks.LedgerRepository)
			uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

			<-gate

			resp, err := uc.Transfer(context.Background(), &domain.TransferRequest{
				FromWalletID:   fromID,
				ToWalletID:     toID,
				Amount:         domain.NewDecimal(100),
				IdempotencyKey: idempotencyKey,
			})

			if err != nil {
				errors <- err
			} else {
				results <- resp
			}
		}()
	}

	close(gate)
	wg.Wait()
	close(results)
	close(errors)

	successCount := 0
	for resp := range results {
		successCount++
		assert.True(t, resp.FromNewBalance.Equal(domain.NewDecimal(100).Decimal))
		assert.True(t, resp.ToNewBalance.Equal(domain.NewDecimal(150).Decimal))
	}
	for err := range errors {
		assert.NoError(t, err, "unexpected error: %v", err)
	}

	assert.Equal(t, 2, successCount, "both requests should return the cached response")

	walletRepo.AssertExpectations(t)
	ledgerRepo.AssertExpectations(t)
}

func TestTopUp_IdempotencyGuardInsideTransaction(t *testing.T) {
	db := setupTestDBWithIdempotency(t)
	idempotencyRepo := repository.NewIdempotencyRepository(db)

	walletID := "wallet-1"
	idempotencyKey := "idem-guard"

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

	wallet := domain.Wallet{
		ID:       walletID,
		OwnerID:  "user1",
		Currency: "USD",
		Balance:  domain.NewDecimal(100),
		Status:   domain.WalletStatusActive,
	}

	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Once()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, walletID, tmock.Anything).Return(nil).Once()
	ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.Anything).Return(nil).Once()

	resp1, err := uc.TopUp(context.Background(), walletID, &domain.TopUpRequest{
		Amount:         domain.NewDecimal(50),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp1.NewBalance.Equal(domain.NewDecimal(150).Decimal))

	walletRepo2 := new(mocks.WalletRepository)
	ledgerRepo2 := new(mocks.LedgerRepository)
	uc2 := usecase.NewWalletUsecase(db, walletRepo2, ledgerRepo2, idempotencyRepo, time.Second*5, logger.New())

	resp2, err := uc2.TopUp(context.Background(), walletID, &domain.TopUpRequest{
		Amount:         domain.NewDecimal(50),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp2.NewBalance.Equal(domain.NewDecimal(150).Decimal))
	assert.Equal(t, resp1.LedgerEntry.ID, resp2.LedgerEntry.ID)

	walletRepo2.AssertNotCalled(t, "GetByIDForUpdate")
	walletRepo2.AssertNotCalled(t, "UpdateBalanceTx")
	ledgerRepo2.AssertNotCalled(t, "AppendTx")

	walletRepo.AssertExpectations(t)
	ledgerRepo.AssertExpectations(t)
}

func TestPay_IdempotencyGuardInsideTransaction(t *testing.T) {
	db := setupTestDBWithIdempotency(t)
	idempotencyRepo := repository.NewIdempotencyRepository(db)

	walletID := "wallet-1"
	idempotencyKey := "idem-pay-guard"

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

	wallet := domain.Wallet{
		ID:       walletID,
		OwnerID:  "user1",
		Currency: "USD",
		Balance:  domain.NewDecimal(100),
		Status:   domain.WalletStatusActive,
	}

	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Once()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, walletID, tmock.Anything).Return(nil).Once()
	ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.Anything).Return(nil).Once()

	resp1, err := uc.Pay(context.Background(), walletID, &domain.PaymentRequest{
		Amount:         domain.NewDecimal(30),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp1.NewBalance.Equal(domain.NewDecimal(70).Decimal))

	walletRepo2 := new(mocks.WalletRepository)
	ledgerRepo2 := new(mocks.LedgerRepository)
	uc2 := usecase.NewWalletUsecase(db, walletRepo2, ledgerRepo2, idempotencyRepo, time.Second*5, logger.New())

	resp2, err := uc2.Pay(context.Background(), walletID, &domain.PaymentRequest{
		Amount:         domain.NewDecimal(30),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp2.NewBalance.Equal(domain.NewDecimal(70).Decimal))
	assert.Equal(t, resp1.LedgerEntry.ID, resp2.LedgerEntry.ID)

	walletRepo2.AssertNotCalled(t, "GetByIDForUpdate")
	walletRepo2.AssertNotCalled(t, "UpdateBalanceTx")
	ledgerRepo2.AssertNotCalled(t, "AppendTx")

	walletRepo.AssertExpectations(t)
	ledgerRepo.AssertExpectations(t)
}

func TestTransfer_IdempotencyGuardInsideTransaction(t *testing.T) {
	db := setupTestDBWithIdempotency(t)
	idempotencyRepo := repository.NewIdempotencyRepository(db)

	fromID := "wallet-from"
	toID := "wallet-to"
	idempotencyKey := "idem-transfer-guard"

	fromWallet := domain.Wallet{
		ID:       fromID,
		OwnerID:  "user1",
		Currency: "USD",
		Balance:  domain.NewDecimal(200),
		Status:   domain.WalletStatusActive,
	}
	toWallet := domain.Wallet{
		ID:       toID,
		OwnerID:  "user2",
		Currency: "USD",
		Balance:  domain.NewDecimal(50),
		Status:   domain.WalletStatusActive,
	}

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, fromID).Return(fromWallet, nil).Once()
	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, toID).Return(toWallet, nil).Once()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, fromID, tmock.Anything).Return(nil).Once()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, toID, tmock.Anything).Return(nil).Once()
	ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.Anything).Return(nil).Twice()

	resp1, err := uc.Transfer(context.Background(), &domain.TransferRequest{
		FromWalletID:   fromID,
		ToWalletID:     toID,
		Amount:         domain.NewDecimal(100),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp1.FromNewBalance.Equal(domain.NewDecimal(100).Decimal))
	assert.True(t, resp1.ToNewBalance.Equal(domain.NewDecimal(150).Decimal))

	walletRepo2 := new(mocks.WalletRepository)
	ledgerRepo2 := new(mocks.LedgerRepository)
	uc2 := usecase.NewWalletUsecase(db, walletRepo2, ledgerRepo2, idempotencyRepo, time.Second*5, logger.New())

	resp2, err := uc2.Transfer(context.Background(), &domain.TransferRequest{
		FromWalletID:   fromID,
		ToWalletID:     toID,
		Amount:         domain.NewDecimal(100),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp2.FromNewBalance.Equal(domain.NewDecimal(100).Decimal))
	assert.True(t, resp2.ToNewBalance.Equal(domain.NewDecimal(150).Decimal))

	walletRepo2.AssertNotCalled(t, "GetByIDForUpdate")
	walletRepo2.AssertNotCalled(t, "UpdateBalanceTx")
	ledgerRepo2.AssertNotCalled(t, "AppendTx")

	walletRepo.AssertExpectations(t)
	ledgerRepo.AssertExpectations(t)
}

func TestTopUp_IdempotencyReturnsCachedResponse(t *testing.T) {
	db := setupTestDBWithIdempotency(t)
	idempotencyRepo := repository.NewIdempotencyRepository(db)

	walletID := "wallet-1"
	idempotencyKey := "idem-cached"

	wallet := domain.Wallet{
		ID:       walletID,
		OwnerID:  "user1",
		Currency: "USD",
		Balance:  domain.NewDecimal(100),
		Status:   domain.WalletStatusActive,
	}

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Once()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, walletID, tmock.Anything).Return(nil).Once()
	ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.Anything).Return(nil).Once()

	resp1, err := uc.TopUp(context.Background(), walletID, &domain.TopUpRequest{
		Amount:         domain.NewDecimal(50),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp1.NewBalance.Equal(domain.NewDecimal(150).Decimal))

	resp2, err := uc.TopUp(context.Background(), walletID, &domain.TopUpRequest{
		Amount:         domain.NewDecimal(50),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp2.NewBalance.Equal(domain.NewDecimal(150).Decimal))
	assert.Equal(t, resp1.LedgerEntry.ID, resp2.LedgerEntry.ID, "cached response should be identical")

	walletRepo.AssertExpectations(t)
	ledgerRepo.AssertExpectations(t)
}

func TestPay_IdempotencyReturnsCachedResponse(t *testing.T) {
	db := setupTestDBWithIdempotency(t)
	idempotencyRepo := repository.NewIdempotencyRepository(db)

	walletID := "wallet-1"
	idempotencyKey := "idem-pay-cached"

	wallet := domain.Wallet{
		ID:       walletID,
		OwnerID:  "user1",
		Currency: "USD",
		Balance:  domain.NewDecimal(100),
		Status:   domain.WalletStatusActive,
	}

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Once()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, walletID, tmock.Anything).Return(nil).Once()
	ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.Anything).Return(nil).Once()

	resp1, err := uc.Pay(context.Background(), walletID, &domain.PaymentRequest{
		Amount:         domain.NewDecimal(30),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp1.NewBalance.Equal(domain.NewDecimal(70).Decimal))

	resp2, err := uc.Pay(context.Background(), walletID, &domain.PaymentRequest{
		Amount:         domain.NewDecimal(30),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp2.NewBalance.Equal(domain.NewDecimal(70).Decimal))
	assert.Equal(t, resp1.LedgerEntry.ID, resp2.LedgerEntry.ID, "cached response should be identical")

	walletRepo.AssertExpectations(t)
	ledgerRepo.AssertExpectations(t)
}

func TestTransfer_IdempotencyReturnsCachedResponse(t *testing.T) {
	db := setupTestDBWithIdempotency(t)
	idempotencyRepo := repository.NewIdempotencyRepository(db)

	fromID := "wallet-from"
	toID := "wallet-to"
	idempotencyKey := "idem-transfer-cached"

	fromWallet := domain.Wallet{
		ID:       fromID,
		OwnerID:  "user1",
		Currency: "USD",
		Balance:  domain.NewDecimal(200),
		Status:   domain.WalletStatusActive,
	}
	toWallet := domain.Wallet{
		ID:       toID,
		OwnerID:  "user2",
		Currency: "USD",
		Balance:  domain.NewDecimal(50),
		Status:   domain.WalletStatusActive,
	}

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, fromID).Return(fromWallet, nil).Once()
	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, toID).Return(toWallet, nil).Once()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, fromID, tmock.Anything).Return(nil).Once()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, toID, tmock.Anything).Return(nil).Once()
	ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.Anything).Return(nil).Twice()

	resp1, err := uc.Transfer(context.Background(), &domain.TransferRequest{
		FromWalletID:   fromID,
		ToWalletID:     toID,
		Amount:         domain.NewDecimal(100),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp1.FromNewBalance.Equal(domain.NewDecimal(100).Decimal))
	assert.True(t, resp1.ToNewBalance.Equal(domain.NewDecimal(150).Decimal))

	resp2, err := uc.Transfer(context.Background(), &domain.TransferRequest{
		FromWalletID:   fromID,
		ToWalletID:     toID,
		Amount:         domain.NewDecimal(100),
		IdempotencyKey: idempotencyKey,
	})
	assert.NoError(t, err)
	assert.True(t, resp2.FromNewBalance.Equal(domain.NewDecimal(100).Decimal))
	assert.True(t, resp2.ToNewBalance.Equal(domain.NewDecimal(150).Decimal))

	walletRepo.AssertExpectations(t)
	ledgerRepo.AssertExpectations(t)
}

func TestTopUp_IdempotencyWithoutKey(t *testing.T) {
	db := setupTestDBWithIdempotency(t)
	idempotencyRepo := repository.NewIdempotencyRepository(db)

	walletID := "wallet-1"
	wallet := domain.Wallet{
		ID:       walletID,
		OwnerID:  "user1",
		Currency: "USD",
		Balance:  domain.NewDecimal(100),
		Status:   domain.WalletStatusActive,
	}

	walletRepo := new(mocks.WalletRepository)
	ledgerRepo := new(mocks.LedgerRepository)
	uc := usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, time.Second*5, logger.New())

	walletRepo.On("GetByIDForUpdate", tmock.Anything, tmock.Anything, walletID).Return(wallet, nil).Twice()
	walletRepo.On("UpdateBalanceTx", tmock.Anything, tmock.Anything, walletID, tmock.Anything).Return(nil).Twice()
	ledgerRepo.On("AppendTx", tmock.Anything, tmock.Anything, tmock.Anything).Return(nil).Twice()

	resp1, err := uc.TopUp(context.Background(), walletID, &domain.TopUpRequest{
		Amount: domain.NewDecimal(50),
	})
	assert.NoError(t, err)
	assert.True(t, resp1.NewBalance.Equal(domain.NewDecimal(150).Decimal))

	resp2, err := uc.TopUp(context.Background(), walletID, &domain.TopUpRequest{
		Amount: domain.NewDecimal(50),
	})
	assert.NoError(t, err)
	assert.True(t, resp2.NewBalance.Equal(domain.NewDecimal(150).Decimal))
	assert.NotEqual(t, resp1.LedgerEntry.ID, resp2.LedgerEntry.ID, "without idempotency key, each request creates a new ledger entry")

	walletRepo.AssertExpectations(t)
	ledgerRepo.AssertExpectations(t)
}
