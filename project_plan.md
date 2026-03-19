# PayCalc - Project Plan & Architecture Decisions

## Overview
PayCalc is a BNPL (Buy Now, Pay Later) loan amortization and payment engine inspired by Affirm's core product. It demonstrates backend engineering skills including financial calculations, API design, authentication, and data modeling.

## Architecture Decisions

### Why shopspring/decimal for Money
Floating-point arithmetic is fundamentally unsuitable for financial calculations. The classic example: `0.1 + 0.2 != 0.3` in IEEE 754. In a system processing thousands of transactions, these rounding errors compound into real money discrepancies.

shopspring/decimal provides:
- Arbitrary precision decimal arithmetic
- Predictable rounding behavior (banker's rounding)
- String-based storage (no precision loss in serialization)
- Industry standard for Go financial applications

### Why SQLite with modernc.org/sqlite
- **Pure Go**: No CGO dependency, compiles on any platform without a C compiler
- **Portable**: Single-file database, easy to develop and test
- **Production path**: The schema and queries are designed to migrate directly to PostgreSQL when scaling demands it

### Why Simple Interest (not Compound)
Affirm's 0% APR model is the flagship. For interest-bearing loans, simple interest is more consumer-friendly and transparent -- you know the total cost upfront. This aligns with Affirm's mission of honest financial products.

### Why Sequential Payment Enforcement
Requiring payments in installment order prevents partial skip-ahead that could complicate accounting. This mirrors how most BNPL providers handle installment payments.

### Why JWT for Authentication
- Stateless: No server-side session storage
- Standard: Widely understood, easy to integrate with frontends
- Sufficient for a demonstration project; production would add refresh tokens and token rotation

## Future Scaling Considerations

### Database Migration to PostgreSQL
The current SQLite schema is designed with PostgreSQL compatibility in mind:
- TEXT UUIDs for primary keys (UUID type in PostgreSQL)
- Standard SQL types and constraints
- No SQLite-specific features used

### Event Streaming with Kafka
Payment processing events could be published to Kafka topics:
- `loan.created` - New loan origination events
- `payment.processed` - Payment completion events
- `payment.late` - Late payment alerts
- `loan.paid_off` - Loan completion events

This enables downstream consumers for:
- Real-time analytics dashboards
- Risk scoring model updates
- Notification services
- Audit logging

### Horizontal Scaling
- Move to PostgreSQL for concurrent access
- Add Redis for JWT blacklisting and rate limiting
- Deploy behind a load balancer with health checks
- Implement idempotency keys for payment processing

### Additional Features Roadmap
- Webhook notifications for payment reminders
- Merchant integration API
- Credit risk assessment engine
- Multi-currency support
- Partial payment processing
- Payment plan modification (term extension)
