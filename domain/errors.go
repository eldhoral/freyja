package domain

import (
	"fmt"
	"net/http"
)

type AppError struct {
	HttpStatus  int    `json:"-"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Description)
}

func NewAppError(httpStatus int, code string, description string) *AppError {
	return &AppError{
		HttpStatus:  httpStatus,
		Code:        code,
		Description: description,
	}
}

var (
	ErrWalletNotFound       = NewAppError(http.StatusNotFound, "WL001", "wallet not found")
	ErrWalletAlreadyExists  = NewAppError(http.StatusConflict, "WL002", "wallet already exists for this currency")
	ErrInsufficientBalance  = NewAppError(http.StatusUnprocessableEntity, "WL003", "insufficient balance")
	ErrCurrencyMismatch     = NewAppError(http.StatusUnprocessableEntity, "WL004", "currency mismatch: transfer requires same currency")
	ErrWalletSuspended      = NewAppError(http.StatusForbidden, "WL005", "wallet is suspended")
	ErrInvalidAmount        = NewAppError(http.StatusBadRequest, "WL006", "amount must be positive")
	ErrAmountTooSmall       = NewAppError(http.StatusBadRequest, "WL007", "amount is below the smallest allowed unit (0.01)")
	ErrInvalidCurrency      = NewAppError(http.StatusBadRequest, "WL008", "invalid currency code")
	ErrSameWalletTransfer   = NewAppError(http.StatusBadRequest, "WL009", "cannot transfer to the same wallet")
	ErrTargetWalletNotFound = NewAppError(http.StatusNotFound, "WL010", "target wallet not found")
	ErrDuplicateRequest     = NewAppError(http.StatusConflict, "WL011", "duplicate request: this operation has already been processed")
)

var (
	ErrInternalServer = NewAppError(http.StatusInternalServerError, "SY001", "internal server error")
)
