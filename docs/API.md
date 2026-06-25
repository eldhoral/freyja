# API Endpoints

All APIs run on the configured `SERVER_ADDRESS` (default `:8080`).

---

## Wallet Endpoints

### POST /wallets — Create a new wallet

Creates a wallet for a user in the specified currency. One wallet per currency per user.

**Request** (`application/json`)

```json
{
    "owner_id": "user-123",
    "currency": "USD"
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `owner_id` | string | yes | User identifier |
| `currency` | string | yes | ISO 4217 currency code (e.g., USD, EUR, IDR) |

**Response** `201 Created`

```json
{
    "id": "a1b2c3d4-...",
    "owner_id": "user-123",
    "currency": "USD",
    "balance": "0",
    "status": "ACTIVE"
}
```

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `WL002` | 409 | Wallet already exists for this currency |
| `WL008` | 400 | Invalid currency code |

---

### POST /wallets/{id}/topup — Top-up a wallet

Adds money to a wallet. Amount is rounded to 2 decimal places. Supports idempotency via `idempotency_key`.

**Request** (`application/json`)

```json
{
    "amount": 100.50,
    "idempotency_key": "req-abc-123"
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `amount` | decimal | yes | Positive amount (min 0.01) |
| `idempotency_key` | string | no | Unique key to prevent duplicate processing |

**Response** `200 OK`

```json
{
    "wallet_id": "a1b2c3d4-...",
    "new_balance": "150.50",
    "currency": "USD",
    "ledger_entry": {
        "id": "e5f6g7h8-...",
        "wallet_id": "a1b2c3d4-...",
        "entry_type": "TOPUP",
        "amount": "100.50",
        "currency": "USD",
        "created_at": "2026-06-23T10:00:00Z"
    }
}
```

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `WL001` | 404 | Wallet not found |
| `WL005` | 403 | Wallet is suspended |
| `WL006` | 400 | Amount must be positive |
| `WL007` | 400 | Amount below smallest unit (0.01) |

---

### POST /wallets/{id}/pay — Make a payment

Spends money from a wallet. Balance cannot go negative. Supports idempotency.

**Request** (`application/json`)

```json
{
    "amount": 30.00,
    "idempotency_key": "req-def-456"
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `amount` | decimal | yes | Positive amount (min 0.01) |
| `idempotency_key` | string | no | Unique key to prevent duplicate processing |

**Response** `200 OK`

```json
{
    "wallet_id": "a1b2c3d4-...",
    "new_balance": "70.00",
    "currency": "USD",
    "ledger_entry": {
        "id": "i9j0k1l2-...",
        "wallet_id": "a1b2c3d4-...",
        "entry_type": "PAYMENT",
        "amount": "-30.00",
        "currency": "USD",
        "created_at": "2026-06-23T10:05:00Z"
    }
}
```

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `WL001` | 404 | Wallet not found |
| `WL003` | 422 | Insufficient balance |
| `WL005` | 403 | Wallet is suspended |
| `WL006` | 400 | Amount must be positive |
| `WL007` | 400 | Amount below smallest unit (0.01) |

---

### POST /wallets/transfer — Transfer between wallets

Moves money between two wallets. Both wallets must have the same currency. Debit and credit are atomic. Supports idempotency.

**Request** (`application/json`)

```json
{
    "from_wallet_id": "a1b2c3d4-...",
    "to_wallet_id": "m3n4o5p6-...",
    "amount": 50.00,
    "idempotency_key": "req-ghi-789"
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `from_wallet_id` | string | yes | Source wallet ID |
| `to_wallet_id` | string | yes | Destination wallet ID |
| `amount` | decimal | yes | Positive amount (min 0.01) |
| `idempotency_key` | string | no | Unique key to prevent duplicate processing |

**Response** `200 OK`

```json
{
    "from_wallet_id": "a1b2c3d4-...",
    "to_wallet_id": "m3n4o5p6-...",
    "amount": "50.00",
    "currency": "USD",
    "from_new_balance": "50.00",
    "to_new_balance": "70.00"
}
```

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `WL001` | 404 | Wallet not found |
| `WL003` | 422 | Insufficient balance |
| `WL004` | 422 | Currency mismatch |
| `WL005` | 403 | Wallet is suspended |
| `WL006` | 400 | Amount must be positive |
| `WL007` | 400 | Amount below smallest unit (0.01) |
| `WL009` | 400 | Cannot transfer to the same wallet |
| `WL010` | 404 | Target wallet not found |

---

### POST /wallets/{id}/suspend — Suspend a wallet

Blocks all operations (top-up, pay, transfer) on a wallet.

**Response** `200 OK`

```json
{
    "wallet_id": "a1b2c3d4-...",
    "status": "SUSPENDED"
}
```

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `WL001` | 404 | Wallet not found |

---

### GET /wallets/{id} — Get wallet details

Returns the current balance, currency, and status. Also verifies ledger consistency on each read.

**Response** `200 OK`

```json
{
    "id": "a1b2c3d4-...",
    "owner_id": "user-123",
    "currency": "USD",
    "balance": "150.50",
    "status": "ACTIVE"
}
```

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `WL001` | 404 | Wallet not found |

---

## Error Response Format

All errors follow this structure:

```json
{
    "code": "WL003",
    "message": "insufficient balance"
}
```

| Field | Description |
|---|---|
| `code` | Application error code (e.g., `WL003`) |
| `message` | Human-readable description |

---

## Error Code Reference

| Code | HTTP | Description |
|---|---|---|
| `WL001` | 404 | Wallet not found |
| `WL002` | 409 | Wallet already exists for this currency |
| `WL003` | 422 | Insufficient balance |
| `WL004` | 422 | Currency mismatch |
| `WL005` | 403 | Wallet is suspended |
| `WL006` | 400 | Amount must be positive |
| `WL007` | 400 | Amount below smallest unit (0.01) |
| `WL008` | 400 | Invalid currency code |
| `WL009` | 400 | Cannot transfer to the same wallet |
| `WL010` | 404 | Target wallet not found |
| `WL011` | 409 | Duplicate request (idempotency) |
| `SY001` | 500 | Internal server error |
| `REQ001` | 400 | Invalid request body |

---

## Idempotency

Top-up, payment, and transfer endpoints accept an optional `idempotency_key`. If the same key is sent again, the original response is returned without re-executing the operation. This prevents duplicate charges from network retries.

```bash
# First request — processed
curl -X POST http://localhost:8080/wallets/w1/topup \
  -H "Content-Type: application/json" \
  -d '{"amount": 100.00, "idempotency_key": "req-001"}'

# Second request with same key — returns cached response
curl -X POST http://localhost:8080/wallets/w1/topup \
  -H "Content-Type: application/json" \
  -d '{"amount": 100.00, "idempotency_key": "req-001"}'
```