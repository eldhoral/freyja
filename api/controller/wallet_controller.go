package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"voca/domain"
	"voca/usecase"
)

type WalletController struct {
	WalletUsecase *usecase.WalletUsecase
}

func (wc *WalletController) CreateWallet(c *gin.Context) {
	var req domain.CreateWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse("REQ001", err.Error()))
		return
	}

	resp, err := wc.WalletUsecase.CreateWallet(c, &req)
	if err != nil {
		status, code, msg := appErrorDetails(err)
		c.JSON(status, domain.ErrorResponse(code, msg))
		return
	}

	c.JSON(http.StatusCreated, domain.SuccessResponse(resp))
}

func (wc *WalletController) TopUp(c *gin.Context) {
	walletID := c.Param("id")

	var req domain.TopUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse("REQ001", err.Error()))
		return
	}

	resp, err := wc.WalletUsecase.TopUp(c, walletID, &req)
	if err != nil {
		status, code, msg := appErrorDetails(err)
		c.JSON(status, domain.ErrorResponse(code, msg))
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse(resp))
}

func (wc *WalletController) Pay(c *gin.Context) {
	walletID := c.Param("id")

	var req domain.PaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse("REQ001", err.Error()))
		return
	}

	resp, err := wc.WalletUsecase.Pay(c, walletID, &req)
	if err != nil {
		status, code, msg := appErrorDetails(err)
		c.JSON(status, domain.ErrorResponse(code, msg))
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse(resp))
}

func (wc *WalletController) Transfer(c *gin.Context) {
	var req domain.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse("REQ001", err.Error()))
		return
	}

	resp, err := wc.WalletUsecase.Transfer(c, &req)
	if err != nil {
		status, code, msg := appErrorDetails(err)
		c.JSON(status, domain.ErrorResponse(code, msg))
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse(resp))
}

func (wc *WalletController) SuspendWallet(c *gin.Context) {
	walletID := c.Param("id")

	resp, err := wc.WalletUsecase.SuspendWallet(c, walletID)
	if err != nil {
		status, code, msg := appErrorDetails(err)
		c.JSON(status, domain.ErrorResponse(code, msg))
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse(resp))
}

func (wc *WalletController) GetWallet(c *gin.Context) {
	walletID := c.Param("id")

	resp, err := wc.WalletUsecase.GetWallet(c, walletID)
	if err != nil {
		status, code, msg := appErrorDetails(err)
		c.JSON(status, domain.ErrorResponse(code, msg))
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse(resp))
}

func appErrorDetails(err error) (int, string, string) {
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		return appErr.HttpStatus, appErr.Code, appErr.Description
	}
	return http.StatusInternalServerError, "SY001", err.Error()
}
