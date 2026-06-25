# Voca E-Wallet System

A **multi-currency E-Wallet backend** built with Go, GORM, PostgreSQL, and Clean Architecture. This is the core ledger for a fintech gaming platform.

## Features

- **Multi-currency wallets** — one wallet per currency per user (USD, EUR, IDR, etc.)
- **Decimal money handling** — no floating-point; all amounts use `NUMERIC(20,2)` via a GORM-compatible `Decimal` type
- **Atomic transactions** — all balance changes use GORM transactions with `SELECT ... FOR UPDATE` row-level locking
- **Append-only ledger** — every balance change is recorded; balance verified against ledger sum on every read
- **Idempotency** — duplicate top-up/payment/transfer requests are safely handled via `idempotency_keys` table with `ON CONFLICT DO NOTHING` inside the transaction
- **Structured JSON logging** — `log/slog` output with subroutine, wallet ID, and error context
- **Structured errors** — every error carries an HTTP status, app code (`WL001`-`WL011`), and description
- **Unified API response envelope** — all responses wrapped in `{"code": "00", "message": "success", "data": {...}}`

## Architecture

```
Gin Router → WalletController → WalletUsecase → WalletRepository → GORM → PostgreSQL
                                                LedgerRepository
                                                IdempotencyRepository
```

Built on **Clean Architecture** with **GORM** as the ORM:
- **Domain layer** defines entities (`Wallet`, `LedgerEntry`), interfaces, `Decimal` type, `AppError`, and `APIResponse`
- **Usecase layer** orchestrates business rules with atomic GORM transactions, idempotency, and logging
- **Repository layer** implements data access via GORM with row-level locking
- **Controller layer** handles HTTP via Gin, extracts error codes from `AppError`

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for details.

## Quick Start

### Prerequisites

- Go 1.21+
- PostgreSQL 16+
- Docker & Docker Compose (optional)

### Setup

```bash
cp .env.example .env   # configure DB_HOST, DB_PORT, DB_USER, DB_PASS, DB_NAME
```

**Important:** Set `DB_HOST=postgres` and `DB_PORT=5432` in `.env` when running with Docker.

```bash
# Run with Docker
make run-docker

# Or run locally (PostgreSQL must be running)
make run-local
```

The server starts at `http://localhost:8080`. Tables are auto-created by GORM `AutoMigrate`.

## API Response Format

All endpoints return a unified envelope:

**Success:**
```json
{
    "code": "00",
    "message": "success",
    "data": {
        "wallet_id": "42bd5db8-...",
        "new_balance": "1000.50",
        "currency": "EUR",
        "ledger_entry": {...}
    }
}
```

**Error:**
```json
{
    "code": "WL001",
    "message": "wallet not found",
    "data": {}
}
```

## API Examples

### Create wallets

```bash
curl -X POST http://localhost:8080/wallets \
  -H "Content-Type: application/json" \
  -d '{"owner_id": "user1", "currency": "USD"}'

curl -X POST http://localhost:8080/wallets \
  -H "Content-Type: application/json" \
  -d '{"owner_id": "user1", "currency": "EUR"}'
```

### Top-up (with idempotency)

```bash
curl -X POST http://localhost:8080/wallets/{id}/topup \
  -H "Content-Type: application/json" \
  -d '{"amount": 1000.50, "idempotency_key": "topup-001"}'
```

### Payment

```bash
curl -X POST http://localhost:8080/wallets/{id}/pay \
  -H "Content-Type: application/json" \
  -d '{"amount": 200.10, "idempotency_key": "pay-001"}'
```

### Transfer (same currency only)

```bash
curl -X POST http://localhost:8080/wallets/transfer \
  -H "Content-Type: application/json" \
  -d '{"from_wallet_id": "{id1}", "to_wallet_id": "{id2}", "amount": 300.40, "idempotency_key": "transfer-001"}'
```

### Check balance

```bash
curl http://localhost:8080/wallets/{id}
```

### Suspend wallet

```bash
curl -X POST http://localhost:8080/wallets/{id}/suspend
```

## API Reference

See [docs/API.md](docs/API.md) for complete endpoint documentation with request/response schemas and error codes.

## Makefile Commands

| Command | Purpose |
|---|---|
| `make test` | Run all unit tests |
| `make run-local` | Build and run (without Docker) |
| `make run-docker` | Build and run (with Docker) |
| `make mock` | Generate mocks via mockery |
| `make test-cover` | Run tests with coverage |
| `make test-race` | Run tests with race detector |
| `make docker-stop` | Stop Docker containers |
| `make clean` | Remove build artifacts |

## Project Structure

```
.
├── api/
│   ├── controller/wallet_controller.go   # HTTP handlers
│   └── route/                            # Route registration & DI
├── bootstrap/                            # App initialization (env + GORM)
├── cmd/main.go                           # Entry point + AutoMigrate
├── domain/                               # Entities, interfaces, Decimal, errors, APIResponse
│   └── mocks/                            # Generated test mocks
├── internal/logger/                      # Structured JSON logger
├── repository/                           # GORM data access
├── usecase/                              # Business logic (split by operation)
├── docs/                                 # Documentation
├── Makefile
├── Dockerfile                            # Multi-stage build
└── docker-compose.yaml
```

## Running Tests

```bash
make test              # all tests
make test-cover        # with coverage
make test-race         # with race detector
```

Tests use **in-memory SQLite** via GORM for usecase tests and **testify/mock** for mocked repositories — no real database required.

## Key Design Decisions

| Decision | Rationale |
|---|---|
| `shopspring/decimal` + custom GORM `Decimal` type | Exact decimal arithmetic; seamless `NUMERIC(20,2)` serialization |
| `Clauses(Locking)` for `SELECT ... FOR UPDATE` | Row-level locking prevents race conditions on concurrent spends |
| Consistent lock ordering in transfers | Lock wallets by ID order to prevent deadlocks |
| Append-only ledger | Full audit trail; balance verified against `SUM(ledger)` on every read |
| Idempotency guard inside transaction | `SaveTx` with `ON CONFLICT DO NOTHING` runs atomically with wallet operations; prevents double-charge race condition |
| Unified `APIResponse` envelope | All endpoints return `{"code": "00", "message": "success", "data": {...}}` for consistency |
| `log/slog` with JSON output | Structured, machine-parseable logs at every branch |
| `AppError` with code + HTTP status | Controllers extract status via `errors.As`; 12 error codes |
| GORM `AutoMigrate` | Schema auto-created on startup; no manual SQL needed |
| Multi-stage Docker build | ~15 MB final image vs ~400+ MB Go image |
| Usecase split by operation | `wallet_usecase.go` + 7 focused files (create, topup, pay, transfer, suspend, get, helpers) |

## Error Codes

| Code | Description | HTTP Status |
|---|---|---|
| `WL001` | wallet not found | 404 |
| `WL002` | wallet already exists for this currency | 409 |
| `WL003` | insufficient balance | 422 |
| `WL004` | currency mismatch: transfer requires same currency | 422 |
| `WL005` | wallet is suspended | 403 |
| `WL006` | amount must be positive | 400 |
| `WL007` | amount is below the smallest allowed unit (0.01) | 400 |
| `WL008` | invalid currency code | 400 |
| `WL009` | cannot transfer to the same wallet | 400 |
| `WL010` | target wallet not found | 404 |
| `WL011` | duplicate request: this operation has already been processed | 409 |
| `REQ001` | invalid request body | 400 |
| `SY001` | internal server error | 500 |

## License

Apache 2.0 — see [LICENSE](LICENSE)