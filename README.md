# MiniBank

[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go)](https://golang.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15+-336791?style=flat-square&logo=postgresql)](https://www.postgresql.org/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=flat-square&logo=docker)](https://www.docker.com/)

A production-level demonstration of ACID transactions, concurrency control, and PostgreSQL in Go. This educational pet project showcases how to build a robust banking system that handles concurrent money transfers safely.

## 🎯 Key Features

- **ACID Compliance**: Full transaction support with atomicity, consistency, isolation, and durability
- **Concurrency Safety**: Deadlock prevention using row-level locking and ordered account access
- **Clean Architecture**: Clear separation between domain, repository, usecase, and delivery layers
- **PostgreSQL Integration**: Advanced use of transactions, SELECT FOR UPDATE, and connection pooling
- **Stress Testing**: Built-in concurrent transfer test to validate transaction safety
- **Graceful Shutdown**: HTTP server with proper signal handling
- **Error Handling**: Production-grade error wrapping with context

## 📋 Project Structure

```
.
├── cmd/
│   ├── minibank/        # Main application server
│   └── stress/          # Concurrency stress test
├── internal/
│   ├── domain/          # Domain models (User, Account, Transfer)
│   ├── repository/      # Data access layer (PostgreSQL)
│   ├── usecase/         # Business logic layer
│   └── delivery/
│       └── http/        # HTTP handlers (Gin)
├── migrations/          # SQL database migrations
├── docker-compose.yml   # Docker setup
├── .env.example         # Environment template
└── go.mod              # Go module definition
```

## 🏗 Architecture

### Clean Architecture Layers

**Domain Layer** (`internal/domain/`)
- Pure domain models without external dependencies
- `User`, `Account`, `Transfer` entities
- Transfer status constants

**Repository Layer** (`internal/repository/`)
- Data access abstraction
- PostgreSQL implementation
- Transactional transfer logic with deadlock prevention
- Interface-based design for testability

**Usecase Layer** (`internal/usecase/`)
- Business logic orchestration
- Input validation (amount > 0, different accounts)
- Calls repository methods for persistence

**Delivery Layer** (`internal/delivery/http/`)
- HTTP request/response handling
- Gin framework for routing
- Error mapping to HTTP status codes

## 💾 Database Schema

### Users Table
```sql
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

### Accounts Table
```sql
CREATE TABLE accounts (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    balance BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_accounts_user_id ON accounts(user_id);
```

### Transfers Table
```sql
CREATE TABLE transfers (
    id BIGSERIAL PRIMARY KEY,
    from_account_id BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    to_account_id BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    amount BIGINT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_transfers_account_ids ON transfers(from_account_id, to_account_id);
```

**Note**: Balance is stored in the smallest currency unit (e.g., cents for USD) to avoid floating-point precision issues.

## 🔌 API Reference

### Create User
```
POST /api/users
Response: { "user_id": 1 }
```

### Create Account
```
POST /api/accounts
Body: { "user_id": 1 }
Response: { "account_id": 1 }
```

### Get Account Balance
```
GET /api/accounts/:id
Response: { "id": 1, "user_id": 1, "balance": 10000, "created_at": "2026-05-29T..." }
```

### Transfer Money
```
POST /api/transfers
Body: { "from_account_id": 1, "to_account_id": 2, "amount": 100 }
Response: { "transfer_id": 1 }

Error (400 Bad Request - Insufficient Funds):
{ "error": "insufficient funds" }

Error (400 Bad Request - Invalid Amount):
{ "error": "amount must be positive" }

Error (400 Bad Request - Same Account):
{ "error": "cannot transfer money to yourself" }
```

### Health Check
```
GET /health
Response: { "status": "ok" }
```

## 🚀 Getting Started

### Prerequisites
- Go 1.25+
- PostgreSQL 15+
- Docker & Docker Compose (optional)

### Option 1: Using Docker Compose

1. **Start PostgreSQL and create database**:
```bash
docker-compose up -d
```

2. **Run migrations**:
```bash
# The database schema is created automatically on startup
```

3. **Set environment variables**:
```bash
cp .env.example .env
```

4. **Build and run the server**:
```bash
go build -o minibank ./cmd/minibank
./minibank
```

The server will run on `http://localhost:8080`

### Option 2: Local PostgreSQL

1. **Create database**:
```bash
createdb minibank
```

2. **Run migrations**:
```bash
psql minibank < migrations/001_init.up.sql
```

3. **Configure environment**:
```bash
cat > .env << EOF
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=minibank
APP_PORT=8080
EOF
```

4. **Run the server**:
```bash
go run ./cmd/minibank/main.go
```

### Test the API

```bash
# Create a user
curl -X POST http://localhost:8080/api/users

# Create accounts
curl -X POST http://localhost:8080/api/accounts \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1}'

curl -X POST http://localhost:8080/api/accounts \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1}'

# Set initial balance (directly in DB for demo)
psql minibank -c "UPDATE accounts SET balance = 10000 WHERE id = 1"

# Transfer money
curl -X POST http://localhost:8080/api/transfers \
  -H "Content-Type: application/json" \
  -d '{"from_account_id": 1, "to_account_id": 2, "amount": 100}'

# Check balance
curl http://localhost:8080/api/accounts/1
```

## 🔒 Concurrency & ACID

### How ACID is Implemented

**Atomicity**: PostgreSQL transactions ensure all-or-nothing execution. If any SQL statement fails, the entire transaction rolls back via `defer tx.Rollback()`.

**Consistency**: Business logic validates invariants (sufficient funds, positive amounts) before updates. Database constraints (foreign keys, NOT NULL) ensure data integrity.

**Isolation**: Using `SELECT FOR UPDATE` with transaction isolation level READ COMMITTED prevents dirty reads and lost updates.

**Durability**: PostgreSQL ensures committed transactions persist in the WAL (Write-Ahead Log).

### Deadlock Prevention

The critical pattern for preventing deadlocks:

```go
// Sort account IDs to ensure consistent lock order
firstID, secondID := fromID, toID
if firstID > secondID {
    firstID, secondID = secondID, firstID
}

// Lock in sorted order
const lockQuery = `SELECT id FROM accounts WHERE id = $1 FOR UPDATE`
tx.Exec(ctx, lockQuery, firstID)
tx.Exec(ctx, lockQuery, secondID)
```

**Why this works:**
1. **Transaction A** (account 1→2) locks: `SELECT FOR UPDATE id=1, id=2`
2. **Transaction B** (account 2→1) locks: `SELECT FOR UPDATE id=1, id=2`

Both transactions lock in the same order, preventing circular wait conditions. Without this, Transaction A could lock account 1 while Transaction B locks account 2, then both try to lock the other account, causing a deadlock.

### Race Condition Protection

Without transactions, concurrent transfers could cause:

```
Initial State: Account 1 balance = 1000

Transfer A: Read balance (1000) → Deduct 500 → Write 500
Transfer B: Read balance (1000) → Deduct 500 → Write 500

Final (WRONG): 500 (should be 0)
```

**Solution**: Row-level locks within a transaction ensure reads and writes are atomic:

```sql
BEGIN;
SELECT balance FROM accounts WHERE id = 1 FOR UPDATE;
-- Other transactions must wait here
UPDATE accounts SET balance = balance - amount WHERE id = 1;
COMMIT;
```

### Stress Test

The included stress test verifies transaction safety under high concurrency:

```bash
go run ./cmd/stress/main.go
```

**What it does:**
- Spawns 20 concurrent goroutines
- Each transfers 100 cents from account 1 to account 2
- Expected final balance: 10000 - (20 * 100) = 8000

**Verification:**
If any transfers fail or race conditions occur, the final balance won't match. Since transactions are atomic, either all 20 transfers succeed or none do.

## 🔧 Development

### Build
```bash
go build -o minibank ./cmd/minibank
go build -o stress-test ./cmd/stress
```

### Run Tests
```bash
go test ./...
```

### Format Code
```bash
go fmt ./...
```

### Lint
```bash
golangci-lint run ./...
```

## 📊 Performance Considerations

- **Connection Pooling**: Uses `pgxpool.Pool` with default settings (max 4 connections)
- **Indexes**: Composite index on `(from_account_id, to_account_id)` for transfer history queries
- **Lock Granularity**: Row-level locks minimize blocking on concurrent transfers to different accounts
- **Context Timeout**: 5-second timeout for database connections, 10-second timeout for HTTP requests


## 📝 Code Quality

- **Error Handling**: All errors wrapped with context using `fmt.Errorf(...: %w)`
- **Documentation**: Go Doc comments on all exported functions and types
- **Context Usage**: `context.Context` used consistently for cancellation and timeout
- **Clean Architecture**: Strict layer separation, no circular dependencies
- **Naming**: Clear, descriptive identifiers following Go conventions


## 📄 License

This project is for educational purposes.
