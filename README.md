# Transaction Logger API

REST API for logging and managing financial transactions. Built with Go standard library.

## Quick Start

```bash
go run ./cmd/api/
```

Server starts on http://localhost:8080

Open http://localhost:8080 in browser to use the web interface.

## API Endpoints

### Create Transaction

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "type": "deposit",
    "account_to": "ACC001",
    "amount": 100.50,
    "currency": "USD",
    "description": "Initial deposit"
  }'
```

Response `201 Created`:
```json
{
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "type": "deposit",
    "account_to": "ACC001",
    "amount": 100.50,
    "currency": "USD",
    "status": "completed",
    "created_at": "2026-03-04T12:00:00+05:00"
  }
}
```

### Get Transaction by ID

```bash
curl http://localhost:8080/api/v1/transactions/{id}
```

### List Transactions

```bash
curl "http://localhost:8080/api/v1/transactions?account_id=ACC001&type=deposit&status=completed"
```

Query parameters:
- `account_id` — filter by account
- `type` — `deposit`, `withdrawal`, `transfer`
- `status` — `completed`, `pending`, `failed`
- `from_date` — start date (ISO 8601)
- `to_date` — end date (ISO 8601)

### Get Balance

```bash
curl http://localhost:8080/api/v1/balance/ACC001
```

### Health Check

```bash
curl http://localhost:8080/health
```

## Transaction Types

| Type | account_from | account_to |
|------|-------------|------------|
| `deposit` | — | required |
| `withdrawal` | — | required |
| `transfer` | required | required |

Supported currencies: `USD`, `EUR`, `RUB`

## Project Structure

```
transaction-logger/
├── cmd/api/main.go           — entry point, routing, DI
├── internal/
│   ├── handler/              — HTTP handlers
│   ├── service/              — business logic
│   ├── storage/              — data persistence (JSON file)
│   └── model/                — data structures, validation
├── web/index.html            — demo frontend
└── data/transactions.json    — data file
```

## Running Tests

```bash
go test ./...

go test -cover ./...

go test -race ./...
```

## Tech Stack

- Go 1.25+
- `net/http` (stdlib) — HTTP server and routing
- `encoding/json` (stdlib) — JSON serialization
- `sync.RWMutex` (stdlib) — thread-safe file access
- `google/uuid` — transaction ID generation
