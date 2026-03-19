# PayCalc - BNPL Loan Amortization & Payment Engine

A production-quality Buy Now, Pay Later (BNPL) backend system inspired by [Affirm's](https://www.affirm.com/) core product. PayCalc enables consumers to split purchases into fixed installments with transparent terms and no hidden fees.

Built as a portfolio project demonstrating backend engineering skills for financial technology applications.

## Architecture

```
Client (curl/CLI)
       |
       v
  Chi Router ──> /health (public)
       |
       v
  JWT Middleware ──> /api/v1/auth/* (public)
       |
       v
  Handlers ──> Request validation, response formatting
       |
       v
  Services ──> Business logic, amortization engine
       |
       v
  Store (SQLite) ──> Data persistence
```

**Stack:**
- **Go** - HTTP server and business logic
- **Chi** - Lightweight, idiomatic HTTP router with middleware
- **SQLite** (modernc.org/sqlite) - Pure-Go database, no CGO required
- **shopspring/decimal** - Exact decimal arithmetic for all money calculations
- **golang-jwt** - Stateless JWT authentication
- **Cobra** - CLI framework

## Key Features

- **0% APR Mode**: Split purchases into equal installments (Affirm's signature product)
- **Simple Interest Mode**: Transparent interest calculations with full amortization schedules
- **Exact Money Arithmetic**: All financial calculations use shopspring/decimal -- never float64
- **Sequential Payment Processing**: Installments must be paid in order
- **Late Payment Detection**: Payments past due date are automatically flagged
- **Full REST API**: CRUD operations with JWT authentication
- **CLI Interface**: Manage loans from the command line

## Quick Start

### Prerequisites
- Go 1.21+ installed

### Setup
```bash
# Clone and navigate to project
cd paycalc

# Install dependencies
go mod tidy

# Seed the database with test data
go run seed/seed.go

# Start the server
go run ./cmd/server
```

The server starts on `http://localhost:8080`.

### Test Credentials (after seeding)
| User  | Email              | Password  |
|-------|--------------------|-----------|
| Alice | alice@example.com  | alice123  |
| Bob   | bob@example.com    | bob123    |

## API Documentation

### Authentication

#### Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","name":"Jane Doe","password":"securepass"}'
```

#### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"alice123"}'
```

Response:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {"id": "...", "email": "alice@example.com", "name": "Alice Johnson"}
}
```

Save the token:
```bash
export TOKEN="eyJhbGciOiJIUzI1NiIs..."
```

### Loans

#### Create a Loan (0% APR)
```bash
curl -X POST http://localhost:8080/api/v1/loans \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "merchant_name": "Amazon",
    "principal_amount": "1200.00",
    "annual_interest_rate": "0.00",
    "term_months": 6
  }'
```

#### Create a Loan (with interest)
```bash
curl -X POST http://localhost:8080/api/v1/loans \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "merchant_name": "Peloton",
    "principal_amount": "5000.00",
    "annual_interest_rate": "10.00",
    "term_months": 12
  }'
```

#### List My Loans
```bash
curl http://localhost:8080/api/v1/loans \
  -H "Authorization: Bearer $TOKEN"
```

#### Get Loan Detail
```bash
curl http://localhost:8080/api/v1/loans/{loan_id} \
  -H "Authorization: Bearer $TOKEN"
```

#### View Amortization Schedule
```bash
curl http://localhost:8080/api/v1/loans/{loan_id}/schedule \
  -H "Authorization: Bearer $TOKEN"
```

#### Get Loan Summary
```bash
curl http://localhost:8080/api/v1/loans/{loan_id}/summary \
  -H "Authorization: Bearer $TOKEN"
```

### Payments

#### Process a Payment
```bash
curl -X POST http://localhost:8080/api/v1/loans/{loan_id}/payments/{payment_id}/pay \
  -H "Authorization: Bearer $TOKEN"
```

### Health Check
```bash
curl http://localhost:8080/health
```

## CLI Documentation

Build the CLI:
```bash
go build -o bin/paycalc-cli ./cmd/cli
```

### Commands

#### Create a Loan
```bash
./bin/paycalc-cli loan create \
  --merchant "Amazon" \
  --amount 1200.00 \
  --term 6 \
  --rate 0 \
  --user-id "user-alice-001"
```

#### List Loans
```bash
./bin/paycalc-cli loan list --user-id "user-alice-001"
```

#### View Amortization Schedule
```bash
./bin/paycalc-cli loan schedule --loan-id {loan_id}
```

#### Process a Payment
```bash
./bin/paycalc-cli loan pay --loan-id {loan_id} --installment 1
```

## Testing

Run all tests:
```bash
go test ./... -v -count=1
```

Test coverage includes:
- **Amortization Engine**: 0% APR schedules (3/6/12 months), simple interest, remainder cent handling
- **HTTP Handlers**: Registration, login, JWT-protected endpoints
- **Loan Service**: Create, list, get with authorization
- **Payment Processing**: Sequential payment, late detection, out-of-order rejection
- **Money Utilities**: Decimal arithmetic, USD formatting, even splitting

## Docker

Build and run with Docker:
```bash
docker-compose up --build
```

Or build manually:
```bash
docker build -t paycalc .
docker run -p 8080:8080 -e JWT_SECRET=your-secret paycalc
```

## Design Decisions

### Why Exact Decimal Arithmetic?
Floating-point numbers cannot represent all decimal fractions exactly. In financial systems, accumulated rounding errors lead to real money discrepancies. `shopspring/decimal` provides arbitrary-precision decimal math, ensuring that `$100.00 / 3 = $33.33 + $33.33 + $33.34` exactly.

### Why 0% APR First?
Affirm's signature product is splitting purchases into interest-free installments. This is the most common use case and the simplest to implement correctly. Interest-bearing loans are supported as a secondary mode.

### Why Simple Interest?
Simple interest (`I = P * r * t`) is more transparent than compound interest. The total cost is known upfront at loan creation. This aligns with Affirm's mission of honest, transparent financial products with no hidden fees.

### Why Sequential Payments?
Requiring payments in installment order prevents accounting complexity from partial payments and skip-ahead scenarios. This is standard practice for BNPL providers.

### Why modernc.org/sqlite?
The pure-Go SQLite implementation eliminates the CGO dependency, making the project compile and run on any platform without a C compiler. The SQL schema is designed to migrate directly to PostgreSQL for production scaling.
