# Payment Service Documentation

## Overview

This is a Gin-based in-memory payment service written in Go. It demonstrates a small layered backend with JWT authentication, ownership checks, concurrent-safe transfers, and integer-based money handling.

Architecture:

```text
HTTP client
  -> Gin router
  -> handlers
  -> services
  -> repositories
  -> in-memory map
```

## Current API Surface

Public endpoints:

- `GET /health`
- `POST /auth/login`

Protected endpoints:

- `GET /balance?account=URN1001`
- `POST /transfer`

Protected endpoints require:

```http
Authorization: Bearer <jwt_token>
```

## Initial Data

The app starts with two in-memory users:

| User ID | Name | Account Number | Balance In Paise | Display Balance |
| --- | --- | --- | ---: | --- |
| `U1` | Alex | `URN1001` | `100000` | `1000.00` |
| `U2` | Bob | `URN1002` | `50000` | `500.00` |

Data is not persisted. Restarting the app resets balances.

## Packages

| Path | Responsibility |
| --- | --- |
| `cmd` | Application entry point and integration tests |
| `internal/bootstrap` | Dependency wiring and route setup |
| `internal/dto/request` | Request DTOs |
| `internal/dto/response` | Response DTOs |
| `internal/handlers/auth` | Login HTTP handler |
| `internal/handlers/transfer` | Balance and transfer HTTP handlers |
| `internal/jwtutil` | HS256 JWT generation and validation |
| `internal/middleware/auth` | Gin auth middleware |
| `internal/money` | Paise-to-rupees formatting helper |
| `internal/models` | User model |
| `internal/repositories` | Repository interfaces and mocks |
| `internal/repositories/user` | In-memory user repository |
| `internal/services/auth` | Login/token service |
| `internal/services/transfer` | Balance and transfer business logic |

## Money Model

The project no longer uses `float64` for money.

Internal representation:

```go
BalanceInPaise int64
AmountInPaise  int64
```

External balance response:

```json
{
  "account_no": "URN1001",
  "balance": "1000.00"
}
```

Formatting helper:

```go
func FormatPaiseToRupees(paise int64) string
```

Examples:

| Paise | Output |
| ---: | --- |
| `100000` | `1000.00` |
| `100050` | `1000.50` |
| `50050` | `500.50` |
| `505` | `5.05` |
| `0` | `0.00` |

## Authentication Details

### Login

Endpoint:

```http
POST /auth/login
```

Request:

```json
{
  "user_id": "U1"
}
```

Response:

```json
{
  "token": "<jwt_token>"
}
```

No password is used because this is an in-memory demo project.

### JWT Secret

The service reads the signing secret from:

```text
JWT_SECRET
```

If missing, it uses this local-development fallback:

```text
local-dev-secret
```

Do not use the fallback in production.

### JWT Claims

JWTs use HS256 and include:

```json
{
  "user_id": "U1",
  "account_number": "URN1001",
  "exp": 1234567890
}
```

### Middleware Context Keys

The auth middleware stores claims in Gin context with:

```text
authenticated_user_id
authenticated_account_number
```

## Authorization Rules

### Balance Ownership

`GET /balance?account=...` only succeeds when the query account matches the authenticated account in the JWT.

Token account:

```text
URN1001
```

Allowed:

```http
GET /balance?account=URN1001
```

Forbidden:

```http
GET /balance?account=URN1002
```

### Transfer Ownership

`POST /transfer` only succeeds when request `from` matches the authenticated account in the JWT.

Allowed:

```json
{
  "from": "URN1001",
  "to": "URN1002",
  "amount_in_paise": 100
}
```

Forbidden:

```json
{
  "from": "URN1002",
  "to": "URN1001",
  "amount_in_paise": 100
}
```

## Endpoint Reference

### `GET /health`

Public endpoint.

Response:

```json
{
  "status": "ok"
}
```

### `POST /auth/login`

Public endpoint.

Status codes:

| Scenario | Status |
| --- | --- |
| Valid `user_id` | `200 OK` |
| Missing `user_id` | `400 Bad Request` |
| Unknown `user_id` | `401 Unauthorized` |

### `GET /balance?account=URN1001`

Protected endpoint.

Required header:

```http
Authorization: Bearer <jwt_token>
```

Status codes:

| Scenario | Status |
| --- | --- |
| Valid token and owned account | `200 OK` |
| Missing/invalid/expired token | `401 Unauthorized` |
| Different account | `403 Forbidden` |
| Missing account query | `400 Bad Request` |
| Account not found | `404 Not Found` |

### `POST /transfer`

Protected endpoint.

Request:

```json
{
  "from": "URN1001",
  "to": "URN1002",
  "amount_in_paise": 100
}
```

Status codes:

| Scenario | Status |
| --- | --- |
| Valid transfer | `200 OK` |
| Missing/invalid/expired token | `401 Unauthorized` |
| `from` does not match authenticated account | `403 Forbidden` |
| Invalid JSON/body | `400 Bad Request` |
| Same account transfer | `400 Bad Request` |
| Insufficient funds | `400 Bad Request` |
| Receiver not found | `400 Bad Request` |

## Local Run

```powershell
cd C:\Users\bkkav\Downloads\payment-service-bhavya\payment-service
$env:GOCACHE="$PWD\.gocache"
$env:GOMODCACHE="$PWD\.gomodcache"
go run cmd/main.go
```

## Example Authenticated Flow

```powershell
$login = Invoke-RestMethod "http://localhost:8080/auth/login" `
  -Method Post `
  -ContentType "application/json" `
  -Body '{"user_id":"U1"}'

$headers = @{ Authorization = "Bearer $($login.token)" }

Invoke-RestMethod "http://localhost:8080/balance?account=URN1001" -Headers $headers

Invoke-RestMethod "http://localhost:8080/transfer" `
  -Method Post `
  -ContentType "application/json" `
  -Headers $headers `
  -Body '{"from":"URN1001","to":"URN1002","amount_in_paise":100}'
```

## Docker

```powershell
docker build -t payment-service:paise-refactor .
docker run --name payment-service-app -p 8080:8080 payment-service:paise-refactor
```

## Tests

```powershell
go test ./...
go test -race ./...
go build ./...
```

Latest validation passed:

```text
go test ./...        PASS
go test -race ./...  PASS
go build ./...       PASS
```

Manual verification passed:

```text
GET /health without token                  -> 200
GET /balance without token                 -> 401
POST /transfer without token               -> 401
POST /auth/login with U1                   -> 200, token returned
GET /balance?account=URN1001 with U1 token -> 200
GET /balance?account=URN1002 with U1 token -> 403
POST /transfer from URN1001 with U1 token  -> 200
POST /transfer from URN1002 with U1 token  -> 403
```

## Explicitly Out Of Scope

The current implementation does not add:

- PostgreSQL
- Redis
- Kafka
- Transaction history
- Idempotency
- Docker Compose
- Swagger
- Password authentication
