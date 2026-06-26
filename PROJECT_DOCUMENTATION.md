# Payment Service Documentation

## 1. Project Overview

This project is a small Go-based payment service that supports two core operations:

- Checking the balance of an account.
- Transferring money from one account to another account.

The service exposes HTTP APIs using the Gin web framework. It stores account data in memory using a Go map, so it does not use Redis, PostgreSQL, MySQL, MongoDB, or any other external database.

The application is intended to demonstrate:

- Clean layered architecture.
- REST API development in Go.
- In-memory repository pattern.
- Concurrent-safe money transfer using per-account mutex locks.
- Unit and integration testing.
- Docker-based packaging.

## 2. Technology Stack

| Area | Technology |
| --- | --- |
| Language | Go |
| Web framework | Gin |
| Logging | Logrus |
| Testing | Go test, Testify |
| Mocking | GoMock |
| Containerization | Docker |
| Data storage | In-memory Go map |

## 3. What This Service Does

The service starts with two predefined users:

| Name | User ID | Account Number | Initial Balance |
| --- | --- | --- | --- |
| Alex | U1 | URN1001 | 1000 |
| Bob | U2 | URN1002 | 500 |

These users are initialized in `internal/bootstrap/bootstrap.go`.

Because storage is in memory, all balance changes are temporary. If the app restarts, balances reset to the initial values above.

## 4. What This Service Does Not Use

This project does not currently use:

- Redis
- Any SQL database
- Any NoSQL database
- Kafka or any message broker
- Authentication
- Authorization
- Persistent storage
- Environment-based configuration

All account data is stored in memory during process runtime.

## 5. Project Structure

```text
payment-service/
|-- cmd/
|   |-- main.go
|   +-- main_test.go
|-- internal/
|   |-- bootstrap/
|   |   +-- bootstrap.go
|   |-- dto/
|   |   |-- request/
|   |   |   +-- transfer_request.go
|   |   +-- response/
|   |       |-- balance_response.go
|   |       +-- transfer_response.go
|   |-- handlers/
|   |   +-- transfer/
|   |       |-- transfer_handler.go
|   |       +-- transfer_handler_test.go
|   |-- logs/
|   |   +-- logger.go
|   |-- models/
|   |   +-- user.go
|   |-- repositories/
|   |   |-- i_user_repository.go
|   |   |-- mock_user_repository.go
|   |   +-- user/
|   |       |-- user_repository.go
|   |       +-- user_repository_test.go
|   +-- services/
|       |-- i_transfer_service.go
|       |-- mock_transfer_service.go
|       +-- transfer/
|           |-- transfer_service.go
|           +-- transfer_service_test.go
|-- Dockerfile
|-- go.mod
|-- go.sum
|-- payment.postman_collection.json
|-- readme.md
+-- request.json
```

## 6. Application Entry Point

The app starts from:

```text
cmd/main.go
```

It does three things:

1. Logs that the payment service is starting.
2. Calls `bootstrap.InitializeApp()`.
3. Runs the Gin HTTP server on port `8080`.

```go
router := bootstrap.InitializeApp()
router.Run(":8080")
```

## 7. Bootstrap and Dependency Wiring

The file `internal/bootstrap/bootstrap.go` creates and connects the application components:

1. Creates the singleton logger.
2. Creates the in-memory user repository with initial users.
3. Creates the transfer service.
4. Creates the HTTP handler.
5. Registers routes on a Gin router.

Registered routes:

| Method | Path | Handler |
| --- | --- | --- |
| GET | `/balance` | `GetBalance` |
| POST | `/transfer` | `PostTransfer` |

## 8. Architecture

The service follows a layered structure:

```text
HTTP Client
    v
Gin Router
    v
Handler Layer
    v
Service Layer
    v
Repository Layer
    v
In-memory map
```

### Handler Layer

Location:

```text
internal/handlers/transfer/transfer_handler.go
```

Responsibilities:

- Read HTTP request parameters and JSON bodies.
- Validate basic request format.
- Call the service layer.
- Convert service responses and errors into HTTP responses.

### Service Layer

Location:

```text
internal/services/transfer/transfer_service.go
```

Responsibilities:

- Enforce business rules.
- Validate transfer rules.
- Lock accounts safely during transfers.
- Call the repository to update balances.

Business rules:

- `from` account cannot be empty.
- `to` account cannot be empty.
- Sender and receiver cannot be the same account.
- Amount must be greater than zero.
- Sender must have enough balance.
- Both accounts must exist.

### Repository Layer

Location:

```text
internal/repositories/user/user_repository.go
```

Responsibilities:

- Store users in memory.
- Fetch users by account number.
- Increment account balance.
- Decrement account balance.

The repository uses:

```go
users map[string]*models.User
```

The key is the account number, for example `URN1001`.

## 9. Data Model

Location:

```text
internal/models/user.go
```

```go
type User struct {
    UserID        string
    Name          string
    AccountNumber string
    Balance       float64
    Mu            sync.Mutex
}
```

Field details:

| Field | Purpose |
| --- | --- |
| `UserID` | Internal user identifier |
| `Name` | User name |
| `AccountNumber` | Account number used for transactions |
| `Balance` | Current account balance |
| `Mu` | Per-user mutex used for concurrency safety |

## 10. Concurrency Handling

The service uses a pessimistic locking approach with `sync.Mutex`.

Each user has its own mutex:

```go
Mu sync.Mutex
```

During a transfer, both accounts are locked before balances are changed.

To avoid deadlocks, locks are acquired in account-number order:

```go
if req.From < req.To {
    fromUser.Mu.Lock()
    toUser.Mu.Lock()
} else {
    toUser.Mu.Lock()
    fromUser.Mu.Lock()
}
```

This prevents two concurrent transfers from locking the same accounts in opposite order.

Example:

- Transfer A: `URN1001 -> URN1002`
- Transfer B: `URN1002 -> URN1001`

Both will still lock accounts in the same sorted order, avoiding deadlock.

## 11. API Documentation

Base URL:

```text
http://localhost:8080
```

### 11.1 Check Balance

Endpoint:

```http
GET /balance?account=URN1001
```

Example PowerShell command:

```powershell
Invoke-RestMethod "http://localhost:8080/balance?account=URN1001"
```

Successful response:

```json
{
  "account_no": "URN1001",
  "balance": 1000
}
```

Missing account query parameter:

```json
{
  "error": "missing account parameter"
}
```

Unknown account:

```json
{
  "error": "user not found"
}
```

Status codes:

| Scenario | HTTP Status |
| --- | --- |
| Account found | `200 OK` |
| Missing account parameter | `400 Bad Request` |
| Account not found | `404 Not Found` |

### 11.2 Transfer Money

Endpoint:

```http
POST /transfer
```

Request body:

```json
{
  "from": "URN1001",
  "to": "URN1002",
  "amount": 100
}
```

Example PowerShell command:

```powershell
Invoke-RestMethod "http://localhost:8080/transfer" `
  -Method Post `
  -ContentType "application/json" `
  -Body '{"from":"URN1001","to":"URN1002","amount":100}'
```

Successful response:

```json
{
  "message": "transfer successful"
}
```

Possible error responses:

```json
{
  "error": "invalid request format"
}
```

```json
{
  "error": "from and to account numbers cannot be empty"
}
```

```json
{
  "error": "cannot transfer to the same user"
}
```

```json
{
  "error": "amount must be positive"
}
```

```json
{
  "error": "insufficient funds"
}
```

```json
{
  "error": "user not found"
}
```

Status codes:

| Scenario | HTTP Status |
| --- | --- |
| Transfer successful | `200 OK` |
| Invalid JSON | `400 Bad Request` |
| Empty account number | `400 Bad Request` |
| Same sender and receiver | `400 Bad Request` |
| Amount is zero or negative | `400 Bad Request` |
| Insufficient funds | `400 Bad Request` |
| Sender or receiver not found | `400 Bad Request` |

## 12. Running Locally Without Docker

From the project root:

```powershell
cd C:\Users\bkkav\Downloads\payment-service-bhavya\payment-service
```

Optional but useful in restricted environments:

```powershell
$env:GOCACHE="$PWD\.gocache"
$env:GOMODCACHE="$PWD\.gomodcache"
```

Download dependencies:

```powershell
go mod download
```

Run the app:

```powershell
go run cmd/main.go
```

The server starts at:

```text
http://localhost:8080
```

## 13. Running With Docker

Build the image:

```powershell
docker build -t payment-service .
```

Run the container:

```powershell
docker run --name payment-service-app -p 8080:8080 payment-service
```

Run in detached mode:

```powershell
docker run -d --name payment-service-app -p 8080:8080 payment-service
```

Check running containers:

```powershell
docker ps
```

View logs:

```powershell
docker logs payment-service-app
```

Stop the container:

```powershell
docker stop payment-service-app
```

Remove the container:

```powershell
docker rm payment-service-app
```

### Dockerfile Note

The current Dockerfile contains:

```dockerfile
COPY ../../ .
```

For a normal build from this project root, this is usually expected to be:

```dockerfile
COPY . .
```

If Docker build fails because of the copy path or missing files, update the Dockerfile copy instruction to `COPY . .`.

## 14. Testing

Run all tests:

```powershell
go test ./...
```

Run tests with coverage:

```powershell
go test ./... -coverprofile=coverage.out
```

View coverage in browser:

```powershell
go tool cover -html=coverage.out
```

Run race-condition checks:

```powershell
go test -race ./...
```

Main tested areas:

| Area | Test File |
| --- | --- |
| Integration tests | `cmd/main_test.go` |
| Handler tests | `internal/handlers/transfer/transfer_handler_test.go` |
| Service tests | `internal/services/transfer/transfer_service_test.go` |
| Repository tests | `internal/repositories/user/user_repository_test.go` |

## 15. Postman Collection

The project includes:

```text
payment.postman_collection.json
```

You can import this file into Postman to test:

- Check balance.
- Transfer money.
- Error cases such as insufficient funds, invalid users, and negative amounts.

## 16. Sample Request File

The file:

```text
request.json
```

contains:

```json
{
  "from": "URN1001",
  "to": "URN1002",
  "amount": 1.0
}
```

This can be used with tools such as ApacheBench or curl-style request testing.

## 17. Logging

Logging is implemented in:

```text
internal/logs/logger.go
```

The logger uses Logrus with JSON formatting.

The logger is implemented as a singleton using `sync.Once`, which ensures only one logger instance is created during the app lifetime.

Example log events:

- Application initialization.
- Route setup.
- Balance lookup.
- Transfer start.
- Transfer success.
- Balance lookup errors.

## 18. Important Runtime Behavior

### Data is not persisted

Balances exist only in memory. Restarting the service resets the balances.

### Transfers mutate in-memory state

If you transfer `1` from `URN1001` to `URN1002`, the balance of `URN1001` decreases and the balance of `URN1002` increases during that runtime.

### Port 8080 must be free

The app listens on port `8080`. If another process is already using this port, the app cannot start.

Check the port:

```powershell
netstat -ano | findstr :8080
```

Stop a process by PID:

```powershell
Stop-Process -Id <PID>
```

## 19. Current Limitations

- No persistent database.
- No Redis.
- No authentication or authorization.
- No account creation API.
- No transaction history.
- No rollback if debit succeeds and credit fails in a future external storage implementation.
- Uses `float64` for money, which is not ideal for production financial systems.
- No configuration file or environment variable support for port selection.
- No health-check endpoint.

## 20. Suggested Future Improvements

Recommended improvements:

- Replace `float64` money values with integer minor units, for example cents or paise.
- Add persistent storage such as PostgreSQL.
- Add Redis only if there is a clear need, such as caching, idempotency keys, distributed locks, or rate limiting.
- Add account creation and account listing APIs.
- Add transaction history.
- Add authentication and authorization.
- Add request validation tags.
- Add structured error response codes.
- Add a `/health` endpoint.
- Add Docker Compose for local development.
- Add configuration through environment variables.
- Improve Dockerfile copy path to support standard root builds.

## 21. Quick Command Reference

Start locally:

```powershell
go run cmd/main.go
```

Run tests:

```powershell
go test ./...
```

Build Docker image:

```powershell
docker build -t payment-service .
```

Run Docker container:

```powershell
docker run --name payment-service-app -p 8080:8080 payment-service
```

Check balance:

```powershell
Invoke-RestMethod "http://localhost:8080/balance?account=URN1001"
```

Transfer money:

```powershell
Invoke-RestMethod "http://localhost:8080/transfer" `
  -Method Post `
  -ContentType "application/json" `
  -Body '{"from":"URN1001","to":"URN1002","amount":1}'
```

## 22. Summary

This project is a concurrent-safe in-memory payment service written in Go. It exposes simple HTTP APIs for balance checks and money transfers, uses mutex locking to protect account balances, and is organized into handler, service, repository, model, DTO, logging, and bootstrap layers.

It is useful as a learning or demonstration project for API development, clean architecture basics, unit testing, mocking, and concurrency handling in Go. It is not production-ready yet because it does not persist data, does not authenticate users, and uses `float64` for monetary values.
