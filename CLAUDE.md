# PayCalc - Dev Notes

## Architecture
- **Go + Chi**: Lightweight HTTP framework with middleware support
- **SQLite (modernc.org/sqlite)**: Pure-Go SQLite driver, no CGO required
- **shopspring/decimal**: All monetary calculations use exact decimal arithmetic -- never float64
- **JWT (golang-jwt/jwt/v5)**: Stateless authentication with HS256 signing
- **Cobra**: CLI framework for command-line interface

## Project Layout
- `cmd/server/` - HTTP server entry point
- `cmd/cli/` - CLI entry point
- `internal/models/` - Data structures
- `internal/handlers/` - HTTP request handlers
- `internal/services/` - Business logic (amortization engine, loan/payment processing)
- `internal/middleware/` - JWT authentication middleware
- `internal/store/` - Data persistence (SQLite implementation)
- `internal/cli/` - CLI command definitions
- `pkg/money/` - Decimal money utilities
- `migrations/` - SQL schema
- `seed/` - Database seeding script

## How to Run
```bash
go mod tidy
go run ./cmd/server         # Start API server on :8080
go run ./cmd/cli loan list  # Use CLI
go run seed/seed.go         # Seed test data
```

## How to Test
```bash
go test ./... -v -count=1
```

## Key Design Decisions
- Amortization schedule is generated at loan creation time and stored as Payment records
- Payments must be made sequentially (no skipping installments)
- Simple interest model: I = P * r * (t/12), not compound interest
- Remainder cents from uneven division always go to the last installment
