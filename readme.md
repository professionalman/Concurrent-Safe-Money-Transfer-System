# Concurrent Money Transfer System in Go

## Overview

This project implements a concurrent-safe and atomic money transfer system built using Go. Users can securely transfer money between accounts and query balances. The project follows **Test-Driven Development (TDD)** methodology, employs SOLID principles, uses a Singleton pattern for logging, and ensures thread-safety through a pessimistic locking strategy (`sync.Mutex`).

All code is extensively tested, providing **100% test coverage**.

---

## Project Structure

```
payment-service/
├── cmd/
│   ├── main.go                 # Application entry point
│   └── main_test.go            # Integration tests
├── internal/
│   ├── bootstrap/
│   │   └── app.go              # Application initialization & dependency injection
│   ├── dto/
│   │   ├── request/
│   │   │   └── transfer_request.go
│   │   └── response/
│   │       ├── balance_response.go
│   │       └── transfer_response.go
│   ├── handlers/
│   │   └── transfer/
│   │       ├── transfer_handler.go
│   │       └── transfer_handler_test.go
│   ├── repositories/
│   │   └── user/
│   │       ├── user_repository.go
│   │       └── user_repository_test.go
│   ├── services/
│   │   └── transfer/
│   │       ├── transfer_service.go
│   │       └── transfer_service_test.go
│   ├── logs/
│   │   └── logger.go           # Singleton logger
│   └── models/
│       └── user.go
├── Dockerfile
├── go.mod
├── go.sum
├── payment.postman_collection.json # Postman API collection
└── README.md
```

---

## Key Features

- **Concurrent-Safe Money Transfers:**  
  Ensures thread-safe money transfers using pessimistic locking (mutex).

- **Atomic Operations:**  
  Balance updates occur atomically, preventing race conditions.

- **Singleton Logger:**  
  Globally accessible logger implemented via `sync.Once`.

- **SOLID Principles & Layered Architecture:**  
  Clear separation into Handlers, Services, and Repositories.

- **Test-Driven Development (TDD):**  
  Every feature is developed and tested incrementally.

---

## How To Run?

### Without Docker (Local Setup):

**Prerequisites:** Go 1.20+

Extract the provided ZIP file:

```bash
unzip payment-service-bhavya.zip
cd payment-service
```

Install Go dependencies:

```bash
go mod tidy
```

Run the application locally:

```bash
go run cmd/main.go
```

Server will start at:
```
http://localhost:8080
```

---

### With Docker:

**Prerequisites:** Docker installed and running.

Extract the ZIP file and build the Docker image:

```bash
unzip payment-service-bhavya.zip
cd payment-service
docker build -t payment-service .
```

Run the Docker container:

```bash
docker run -it -p 8080:8080 payment-service
```

Server will start at:
```
http://localhost:8080
```

---

## API Documentation

This section provides details about the available API endpoints, request formats, and expected responses.

---

### 1. Check Balance

**Endpoint:**
```http
GET http://localhost:8080/balance?account=URN1001
```

**Request Parameters:**
| Parameter  | Type   | Description                          |
|------------|--------|--------------------------------------|
| `account`  | string | The account number to check balance.|

#### **Responses**

| HTTP Code | Response Body | Description |
|-----------|--------------|-------------|
| **200 OK** | ```json { "account_no": "URN1001", "balance": 1000 } ``` | Successful retrieval of balance. |
| **404 Not Found** | ```json { "error": "user not found" } ``` | The account number does not exist. |

---

### 2. Transfer Funds

**Endpoint:**
```http
POST http://localhost:8080/transfer
```

**Request Body:**
```json
{
    "from": "URN1001",
    "to": "URN1002",
    "amount": 200
}
```

#### **Responses**

| HTTP Code | Response Body | Description |
|-----------|--------------|-------------|
| **200 OK** | ```json { "message": "transfer successful" } ``` | Successful transfer. |
| **400 Bad Request** | ```json { "error": "cannot transfer to the same user" } ``` | Sender and receiver accounts are the same. |
| **400 Bad Request** | ```json { "error": "amount must be positive" } ``` | Transfer amount is negative or zero. |
| **400 Bad Request** | ```json { "error": "insufficient funds" } ``` | Sender does not have enough balance. |
| **404 Not Found** | ```json { "error": "user not found" } ``` | Either sender or receiver account does not exist. |


These APIs provide a robust and concurrency-safe way to handle money transfers in the system.


---

## Testing & Coverage

### Unit Tests (100% Coverage)

Run unit tests and view coverage:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Integration Tests

Integration tests are present in the `cmd` directory:

```bash
cd cmd
go test main_test.go
```

### Current Code Coverage Output:

```
ok      payment-service/internal/handlers/transfer      0.525s  coverage: 100.0% of statements
ok      payment-service/internal/repositories/user      0.561s  coverage: 100.0% of statements
ok      payment-service/internal/services/transfer      0.654s  coverage: 100.0% of statements
```

---

## Checking Race Conditions

Use Go's race detector to verify concurrency safety:

```bash
go test -race ./...
```

---

## Logging (Singleton Design Pattern)

- Logger is a singleton, ensuring consistent logging.
- Structured JSON logs (`INFO`, `ERROR`, and `DEBUG`).

**Example Logs:**
```json
{"level":"info","msg":"Transferring 100.00 from URN1001 to URN1002","time":"2025-03-16T10:00:00Z"}
{"level":"error","msg":"user not found: URN9999","time":"2025-03-16T10:00:01Z"}
```

---

## Locking Strategy (Pessimistic Mutex Locking)

- Utilizes pessimistic locking (`sync.Mutex`) for user accounts.
- Locks acquired in ascending order (by account number) to avoid deadlocks.
- Ensures consistent concurrent reads and writes.
- **User-Level Locks:** Each user account has its own mutex, allowing fine-grained locking and preventing contention on the entire data structure.

---

## Postman Collection

Import the provided `payment.postman_collection.json` into Postman to explore preconfigured API endpoints with saved examples.

---

### 🚀 **Stress Test Results (using ApacheBench)**

The `/transfer` API endpoint was stress-tested with the following command:

```bash
ab -n 10000 -c 10 -p request.json -T application/json http://localhost:8080/transfer
```

#### 🔥 **Performance Summary:**

| Metric                  | Value                 |
|-------------------------|-----------------------|
| Server Hostname         | `localhost`           |
| Server Port             | `8080`                |
| Document Path           | `/transfer`           |
| Concurrency Level       | `10`                  |
| Total Requests          | `10000`               |
| Failed Requests         | `0`                   |
| Time Taken              | `2.043 seconds`       |
| Requests per Second     | `4895.52 req/sec`     |
| Mean Time per Request   | `2.043 ms`            |
| Transfer Rate           | `1716.30 kb/s total`  |

#### 📊 **Detailed Connection Times (ms):**

| Operation   | min | mean | median | max |
|-------------|-----|------|--------|-----|
| Connect     | 0   | 0    | 0      | 3   |
| Processing  | 0   | 2    | 1      | 129 |
| Waiting     | 0   | 2    | 1      | 129 |
| **Total**   | 0   | 2    | 1      | 130 |

#### ⏱️ **Request Distribution:**

| Percentile | Response Time |
|------------|---------------|
| 50%        | 1 ms          |
| 66%        | 1 ms          |
| 75%        | 2 ms          |
| 80%        | 2 ms          |
| 90%        | 3 ms          |
| 95%        | 5 ms          |
| 98%        | 8 ms          |
| 99%        | 10 ms         |
| 100%       | 130 ms        |

These results demonstrate that the application handles high concurrency effectively with zero failed requests and excellent throughput.

---

## How to Submit/Share this Project

This project is shared via a ZIP archive named `payment-service-bhavya.zip`.  
The ZIP file includes the complete Git commit history (`.git` folder):

Extract and explore:

```bash
unzip payment-service-bhavya.zip
cd payment-service
```

View commit history:

```bash
git log --oneline
```

*Note:*

- No remote Git repository is used.
- Commit history is preserved locally.

---

## Future Enhancements

- Integration with a persistent database (e.g., PostgreSQL).
- Implement authentication and authorization.
- Add monitoring, tracing, and metrics.

---

## Contribution Guidelines

Feel free to submit improvements or report issues clearly in pull requests or issues.

---

## License

This project is licensed under the MIT License.

