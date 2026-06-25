package route

import (
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"voca/api/controller"
	"voca/internal/logger"
	"voca/repository"
	"voca/usecase"
)

func NewWalletRouter(db *gorm.DB, timeout time.Duration, group *gin.RouterGroup) {
	walletRepo := repository.NewWalletRepository(db)
	ledgerRepo := repository.NewLedgerRepository(db)
	idempotencyRepo := repository.NewIdempotencyRepository(db)
	log := logger.New()

	wc := &controller.WalletController{
		WalletUsecase: usecase.NewWalletUsecase(db, walletRepo, ledgerRepo, idempotencyRepo, timeout, log),
	}

	group.POST("/wallets", wc.CreateWallet)
	group.POST("/wallets/transfer", wc.Transfer)
	group.POST("/wallets/:id/topup", wc.TopUp)
	group.POST("/wallets/:id/pay", wc.Pay)
	group.POST("/wallets/:id/suspend", wc.SuspendWallet)
	group.GET("/wallets/:id", wc.GetWallet)
}
