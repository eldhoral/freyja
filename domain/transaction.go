package domain

type CreateWalletRequest struct {
	OwnerID  string `json:"owner_id" binding:"required"`
	Currency string `json:"currency" binding:"required"`
}

type CreateWalletResponse struct {
	ID       string       `json:"id"`
	OwnerID  string       `json:"owner_id"`
	Currency string       `json:"currency"`
	Balance  Decimal      `json:"balance"`
	Status   WalletStatus `json:"status"`
}

type TopUpRequest struct {
	Amount         Decimal `json:"amount" binding:"required"`
	IdempotencyKey string  `json:"idempotency_key" binding:"required"`
}

type TopUpResponse struct {
	WalletID    string      `json:"wallet_id"`
	NewBalance  Decimal     `json:"new_balance"`
	Currency    string      `json:"currency"`
	LedgerEntry LedgerEntry `json:"ledger_entry"`
}

type PaymentRequest struct {
	Amount         Decimal `json:"amount" binding:"required"`
	IdempotencyKey string  `json:"idempotency_key" binding:"required"`
}

type PaymentResponse struct {
	WalletID    string      `json:"wallet_id"`
	NewBalance  Decimal     `json:"new_balance"`
	Currency    string      `json:"currency"`
	LedgerEntry LedgerEntry `json:"ledger_entry"`
}

type TransferRequest struct {
	FromWalletID   string  `json:"from_wallet_id" binding:"required"`
	ToWalletID     string  `json:"to_wallet_id" binding:"required"`
	Amount         Decimal `json:"amount" binding:"required"`
	IdempotencyKey string  `json:"idempotency_key" binding:"required"`
}

type TransferResponse struct {
	FromWalletID   string  `json:"from_wallet_id"`
	ToWalletID     string  `json:"to_wallet_id"`
	Amount         Decimal `json:"amount"`
	Currency       string  `json:"currency"`
	FromNewBalance Decimal `json:"from_new_balance"`
	ToNewBalance   Decimal `json:"to_new_balance"`
}

type SuspendWalletResponse struct {
	WalletID string       `json:"wallet_id"`
	Status   WalletStatus `json:"status"`
}

type GetWalletResponse struct {
	ID       string       `json:"id"`
	OwnerID  string       `json:"owner_id"`
	Currency string       `json:"currency"`
	Balance  Decimal      `json:"balance"`
	Status   WalletStatus `json:"status"`
}
