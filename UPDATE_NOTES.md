# Update Notes

This file summarizes the local changes made after the initial GitHub upload. These changes are local and have not been pushed yet.

## 1. Paise-Based Money Refactor

### What Changed

The project no longer uses `float64` for money.

Before:

```go
Balance float64
Amount  float64
```

After:

```go
BalanceInPaise int64
AmountInPaise  int64
```

Internal money storage and calculation now use paise as `int64`.

### API Change

Transfer request changed from:

```json
{
  "from": "URN1001",
  "to": "URN1002",
  "amount": 1.0
}
```

to:

```json
{
  "from": "URN1001",
  "to": "URN1002",
  "amount_in_paise": 100
}
```

Balance response changed from a numeric value to a rupee string:

```json
{
  "account_no": "URN1001",
  "balance": "1000.00"
}
```

### Money Helper Added

Added:

```text
internal/money/money.go
```

Function:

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

### Initial Balances

| Account | Balance In Paise | Display Balance |
| --- | ---: | --- |
| `URN1001` | `100000` | `1000.00` |
| `URN1002` | `50000` | `500.00` |

## 2. JWT Authentication And Ownership Checks

### New Public Login Endpoint

Added:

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

Invalid users return `401 Unauthorized`.

### JWT Details

JWTs are signed with HS256.

Claims include:

```json
{
  "user_id": "U1",
  "account_number": "URN1001",
  "exp": 1234567890
}
```

The secret is read from:

```text
JWT_SECRET
```

If missing, the app uses this local-development fallback:

```text
local-dev-secret
```

### New Middleware

Added auth middleware under:

```text
internal/middleware/auth
```

The middleware:

- Reads the `Authorization` header.
- Expects `Bearer <jwt_token>`.
- Validates signature and expiry.
- Stores claims in Gin context.

Context keys:

```text
authenticated_user_id
authenticated_account_number
```

### Protected Routes

Now protected by JWT:

- `GET /balance?account=URN1001`
- `POST /transfer`

Still public:

- `GET /health`
- `POST /auth/login`

### Ownership Rules

Balance ownership:

- Query `account` must match the JWT `account_number`.
- A `URN1001` token cannot read `URN1002`.

Transfer ownership:

- Request `from` must match the JWT `account_number`.
- A `URN1001` token cannot transfer from `URN1002`.

## 3. Dockerfile Update

Before:

```dockerfile
COPY ../../ .
RUN go get -d -v ./...
```

After:

```dockerfile
COPY . .
RUN go mod download
```

## 4. Files Added

- `UPDATE_NOTES.md`
- `internal/dto/request/login_request.go`
- `internal/dto/response/login_response.go`
- `internal/handlers/auth/auth_handler.go`
- `internal/jwtutil/jwt.go`
- `internal/jwtutil/jwt_test.go`
- `internal/middleware/auth/auth_middleware.go`
- `internal/money/money.go`
- `internal/money/money_test.go`
- `internal/services/auth/auth_service.go`
- `internal/services/auth/auth_service_test.go`

## 5. Files Updated

- `Dockerfile`
- `PROJECT_DOCUMENTATION.md`
- `cmd/main_test.go`
- `internal/bootstrap/bootstrap.go`
- `internal/dto/request/transfer_request.go`
- `internal/dto/response/balance_response.go`
- `internal/handlers/transfer/transfer_handler.go`
- `internal/handlers/transfer/transfer_handler_test.go`
- `internal/models/user.go`
- `internal/repositories/i_user_repository.go`
- `internal/repositories/mock_user_repository.go`
- `internal/repositories/user/user_repository.go`
- `internal/repositories/user/user_repository_test.go`
- `internal/services/transfer/transfer_service.go`
- `internal/services/transfer/transfer_service_test.go`
- `payment.postman_collection.json`
- `readme.md`
- `request.json`

## 6. Validation Completed

The following checks passed locally:

```powershell
go test ./...
go test -race ./...
go build ./...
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

Docker was previously verified successfully for the paise refactor image:

```powershell
docker build -t payment-service:paise-refactor .
docker run -d --name payment-service-check -p 8080:8080 payment-service:paise-refactor
```

## 7. Important Notes

- No PostgreSQL was added.
- No Redis was added.
- No Kafka was added.
- No transaction history was added.
- No idempotency keys were added.
- No Docker Compose was added.
- No Swagger was added.
- No GitHub push has been done for these local changes yet.
