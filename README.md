# DeFi Commerce

An e-commerce microservices backend written in Go that supports **both fiat and cryptocurrency payments** behind a unified order and checkout flow.

> **Status:** Early development — the auth/API foundation and PostgreSQL connection pool are in place. Payment rails and additional services are planned on the roadmap below.

---

## Vision

Most e-commerce backends treat fiat and crypto as separate products. DeFi Commerce aims to provide a single, reliable commerce core where customers can pay with either traditional rails (cards, bank transfers) or on-chain assets (stablecoins, native tokens), while merchants manage one catalog, one order lifecycle, and one ledger.

### Key Design Goals
- **Unified Payment Interface** — Abstract fiat and crypto providers behind a common payment adapter so orders stay rail-agnostic.
- **Idempotency & Safe Retries** — Prevent double charges and duplicate fulfillment across webhooks and blockchain confirmations.
- **Finality-Aware Settlement** — Handle instant/webhook fiat events alongside confirmation-tracked on-chain transactions (pending → confirmed → settled).
- **Double-Entry Ledger Ready** — Keep an auditable record of balances, captures, refunds, and payouts across currencies.
- **Microservice Boundaries** — Isolate auth, catalog, orders, and payments so each can scale and deploy independently.

---

## Planned Architecture

```mermaid
flowchart TB
    Client["Web / Mobile Client"] --> GW["API Gateway"]
    GW --> Auth["Auth Service"]
    GW --> Catalog["Product & Inventory Service"]
    GW --> Orders["Order Service"]
    Orders --> Payments["Payment Service"]
    Payments --> Fiat["Fiat Adapter (Stripe / Bank Rails)"]
    Payments --> Crypto["Crypto Adapter (EVM / Stablecoins)"]
    Payments --> Ledger["Ledger & Settlement Service"]
    Orders --> Notify["Notification Service"]
    Auth --> PG[("PostgreSQL")]
    Catalog --> PG
    Orders --> PG
    Payments --> PG
    Ledger --> PG
```

---

## Tech Stack

| Layer | Technology |
| --- | --- |
| Language | Go (`go 1.27.4` in `go.mod`) |
| HTTP Framework | [Gin](https://github.com/gin-gonic/gin) |
| Database | PostgreSQL |
| DB Driver / Pool | [pgx/v5](https://github.com/jackc/pgx) (`pgxpool`) |
| Config / Env | [godotenv](https://github.com/joho/godotenv) |
| Migrations | [golang-migrate](https://github.com/golang-migrate/migrate) (SQL files in `sql/`) |
| Planned: Fiat Rails | Payment gateway adapter (e.g. Stripe, webhooks) |
| Planned: Crypto Rails | EVM-compatible RPC listener, stablecoin (USDC/USDT) checkout, wallet verification |

---

## Current Project Structure

```text
.
├── .env.example                    # Environment variable template
├── .gitignore
├── go.mod                          # Go module definition
├── go.sum                          # Dependency checksums
├── cmd/
│   └── api/
│       └── main.go                 # API entrypoint & Gin server
├── internal/
│   └── database/
│       └── postgres.go             # PostgreSQL pgxpool setup
└── sql/
    └── 001_create_users.up.sql     # Initial users table schema
```

---

## Getting Started

### Prerequisites
- Go installed
- PostgreSQL running locally (or via Docker)
- [`migrate` CLI](https://github.com/golang-migrate/migrate) (optional, for running SQL migrations):
  ```sh
  go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
  ```

### 1. Clone the repository
```sh
git clone https://github.com/nabilmahat/defi-commerce.git
cd defi-commerce
```

### 2. Configure environment variables
Copy `.env.example` to `.env` and fill in your PostgreSQL credentials:

```sh
cp .env.example .env
```

```env
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=your_db_user
DB_PASSWORD=your_db_password
DB_NAME=go-microservice
DB_SSLMODE=disable
```

### 3. Run database migrations
```sh
migrate -path sql -database "postgres://<user>:<password>@localhost:5432/go-microservice?sslmode=disable" up
```

Or run `sql/001_create_users.up.sql` directly against your database.

### 4. Sync dependencies & run the server
```sh
go mod tidy
go run ./cmd/api
```

> **Note:** The server currently binds to `:8080` directly in `cmd/api/main.go`.

### 5. Verify health endpoint
```sh
curl http://localhost:8080/health
```

Expected response:
```json
{
  "database": "connected",
  "status": "healthy"
}
```

---

## Current Endpoints

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/health` | Basic server health response |

---

## Roadmap

- [x] Project scaffold & Go module setup
- [x] PostgreSQL connection pooling via `pgxpool` (`MaxConns=10`, `MinConns=2`)
- [x] Initial `users` table schema
- [x] Basic Gin HTTP server with `/health` endpoint
- [ ] Add `down` migrations & update `/health` to ping PostgreSQL
- [ ] Auth Service (register, login, password hashing, JWT access/refresh tokens)
- [ ] Product & Inventory Service (SKUs, pricing in fiat/crypto display units)
- [ ] Order Service (cart → checkout → order state machine)
- [ ] Unified Payment Service
  - [ ] **Fiat adapter** (checkout sessions, idempotency keys, signed webhook handling, refunds)
  - [ ] **Crypto adapter** (deposit address/intent generation, price quote lock/expiry, chain confirmation watcher, under/overpayment handling)
- [ ] Double-entry ledger & reconciliation
- [ ] Docker Compose setup for local multi-service development
- [ ] Automated tests & CI pipeline

---

## Security Notes
- Never commit `.env`, private keys, webhook secrets, or wallet seeds.
- Always verify webhook signatures for fiat providers and sufficient block confirmations before fulfilling crypto orders.
