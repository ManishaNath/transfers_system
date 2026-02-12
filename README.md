# Internal Transfers System

A production-ready financial transaction system built with Go and PostgreSQL. This application provides HTTP endpoints for managing accounts and processing secure internal fund transfers.

## Features

- **Account Management**: Create accounts with initial balances and query account information
- **Secure Transactions**: Transfer funds between accounts with guaranteed ACID properties
- **Data Integrity**: Uses database transactions and row-level locking to prevent race conditions
- **RESTful API**: Clean, intuitive HTTP endpoints for all operations
- **High Precision**: Supports decimal arithmetic with up to 8 decimal places using NUMERIC types
- **Error Handling**: Comprehensive validation and error messages for all operations
- **Logging**: Structured logging of all operations for debugging and monitoring
- **Docker Support**: Easy setup and deployment with Docker and Docker Compose
- **Testing**: Comprehensive unit tests and benchmarks
- **Clean Code**: Well-organized, documented, and maintainable codebase

## Architecture

The application follows a layered architecture pattern:

```
├── main.go              - Application entry point and router setup
├── handlers/            - HTTP request handlers
├── database/            - Database operations and transactions
├── models/              - Data structures and domain models
└── tests/               - Test suites
```

### Design Decisions

1. **Mutex-based Serialization**: Transactions are serialized using a mutex to ensure consistency and prevent race conditions, even with concurrent requests.

2. **Row-Level Locking**: PostgreSQL's `FOR UPDATE` clause locks rows during transactions to prevent dirty reads.

3. **Decimal Precision**: NUMERIC(20, 8) type preserves decimal precision for financial calculations.

4. **Transaction Isolation**: Each transfer is wrapped in a database transaction with ROLLBACK on failure.

5. **Input Validation**: All inputs are validated at the HTTP handler level before database operations.

## Prerequisites

- **Go** 1.21 or higher
- **PostgreSQL** 12 or higher
- **Docker** and **Docker Compose** (optional, for containerized setup)

## Installation

### Option 1: Local Setup (Manual)

1. Clone the repository:
```bash
git clone <your-repository-url>
cd transfers-system
```

2. Install Go dependencies:
```bash
go mod download
go mod tidy
```

3. Set up PostgreSQL:
```bash
# Create database
createdb transfers

# Or using psql:
psql -U postgres -c "CREATE DATABASE transfers;"
```

4. Configure environment variables (optional):
```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=transfers
export PORT=8080
```

5. Build the application:
```bash
make build
# or: go build -o bin/transfers-system .
```

6. Run the application:
```bash
make run
# or: ./bin/transfers-system
```

The application will automatically initialize the database schema on startup.

### Option 2: Docker Setup

1. Clone the repository:
```bash
git clone <your-repository-url>
cd transfers-system
```

2. Build and run with Docker Compose:
```bash
make docker-up
# or: docker-compose up --build
```

The application and PostgreSQL database will start automatically. Access the API at `http://localhost:8080`.

To stop the containers:
```bash
make docker-down
# or: docker-compose down
```

## Usage

### Health Check

```bash
curl -X GET http://localhost:8080/health
```

Response:
```json
{
  "status": "ok"
}
```

### Create Account

Create a new account with an initial balance.

**Request:**
```bash
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 123,
    "initial_balance": "1000.50"
  }'
```

**Response:**
- Status: 201 Created (success)
- Status: 400 Bad Request (invalid input)
- Status: 409 Conflict (account already exists)

**Notes:**
- `account_id` must be a positive integer and unique
- `initial_balance` must be a valid decimal number (string format)
- Precision: up to 8 decimal places

### Get Account Balance

Retrieve account details and current balance.

**Request:**
```bash
curl -X GET http://localhost:8080/accounts/123
```

**Response (200 OK):**
```json
{
  "account_id": 123,
  "balance": "1000.50"
}
```

**Response (404 Not Found):**
```json
{
  "error": "account 123 not found"
}
```

### Submit Transaction

Transfer funds from one account to another.

**Request:**
```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "source_account_id": 123,
    "destination_account_id": 456,
    "amount": "100.50"
  }'
```

**Response (201 Created):**
```json
{
  "message": "transaction processed successfully"
}
```

**Possible Error Responses:**
- 400 Bad Request: Invalid input or insufficient balance
- 404 Not Found: Source or destination account doesn't exist
- 500 Internal Server Error: Database error

**Error Response Example:**
```json
{
  "error": "insufficient balance: have 50.00, need 100.50"
}
```

## API Endpoint Summary

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/accounts` | Create new account |
| GET | `/accounts/{account_id}` | Get account balance |
| POST | `/transactions` | Submit transaction |

## Testing

Run the test suite:

```bash
# Run all tests
make test
# or: go test -v -race -coverprofile=coverage.out ./...

# Generate coverage report
# Coverage report will be generated at coverage.html
```

Run benchmarks:

```bash
go test -bench=. -benchmem ./...
```

Run tests in Docker:

```bash
make docker-test
# or: docker-compose run --rm app go test -v ./...
```

## Assumptions

1. **Single Currency**: All accounts use the same currency; no currency conversion is needed.

2. **Authentication & Authorization**: Not implemented. The system assumes all API consumers are trusted internal services.

3. **Idempotency**: Transactions are not idempotent. Duplicate requests will create duplicate transactions. In production, implement idempotent keys for safety.

4. **Rate Limiting**: Not implemented. In production, add rate limiting per IP/API key.

5. **Account Deletion**: Not supported. Accounts can only be created and queried.

6. **Concurrency**: The system handles concurrent requests safely using mutex-based serialization and database-level locking. For very high concurrency, consider database-level optimistic locking.

7. **Balance Precision**: Supports up to 8 decimal places. Rounding is handled by PostgreSQL's NUMERIC type.

8. **Negative Balances**: Not allowed. Transactions will be rejected if the source account has insufficient balance.

9. **Audit Trail**: All transactions are logged in the database. Transaction history can be queried via the database directly.

## Development

### Code Formatting

```bash
make fmt
# or: gofmt -s -w .
```

### Linting

```bash
make lint
# or: golangci-lint run ./...
```

Install golangci-lint if not available:
```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### Project Structure

```
transfers-system/
├── main.go                  # Application entry point
├── go.mod                   # Go module definition
├── Dockerfile              # Docker image definition
├── docker-compose.yml      # Docker Compose configuration
├── Makefile                # Development commands
├── README.md               # This file
├── .gitignore             # Git ignore rules
├── models/
│   └── models.go          # Data structures
├── database/
│   └── db.go              # Database operations
├── handlers/
│   └── handlers.go        # HTTP handlers
└── main_test.go           # Test suite
```

## Error Handling

The application implements comprehensive error handling:

### Account Creation Errors

- Invalid account ID (must be positive)
- Invalid balance format
- Account already exists
- Database connection errors

### Transaction Errors

- Account IDs not found
- Insufficient balance
- Invalid amount format
- Source and destination are the same
- Database transaction failures

### Recovery

All database errors trigger automatic ROLLBACK to prevent partial transactions. The mutex ensures consistency across concurrent requests.

## Performance Considerations

1. **Index Optimization**: Indexes on account IDs and transaction source/destination for fast lookups.

2. **Connection Pooling**: PostgreSQL connection pool configured with:
   - Max Open Connections: 25
   - Max Idle Connections: 5

3. **Row Locking**: `SELECT ... FOR UPDATE` prevents concurrent access to the same account.

4. **Sequential Transaction Processing**: Mutex serializes transactions to guarantee consistency.

## Security Considerations

1. **SQL Injection**: All queries use parameterized statements with placeholders ($1, $2, etc.)

2. **Input Validation**: All inputs validated before processing

3. **Database User**: Consider using a dedicated database user with minimal permissions in production

4. **SSL/TLS**: Configure PostgreSQL to use SSL connections in production

5. **API Security**: Add authentication, rate limiting, and CORS in production

## Monitoring

Monitor these key metrics:

- API response times
- Database connection pool utilization
- Transaction error rates
- Account query frequency

The application logs all operations with timestamps for monitoring.

## Troubleshooting

### Connection to Database Failed

```
Error: failed to connect to database
```

**Solution**: Ensure PostgreSQL is running and credentials are correct:
```bash
psql -h localhost -U postgres -d transfers
```

### Port Already in Use

```
Error: listen tcp :8080: bind: address already in use
```

**Solution**: Use a different port:
```bash
PORT=8081 ./bin/transfers-system
```

### Schema Initialization Failed

The schema is automatically created on application startup. If initialization fails, check PostgreSQL logs and ensure the database user has DDL permissions.

## Future Enhancements

- [ ] Account deletion with audit trail
- [ ] Transaction history endpoint with pagination
- [ ] Idempotent transaction processing
- [ ] Rate limiting per API key
- [ ] Webhook notifications for large transactions
- [ ] Analytics dashboard
- [ ] Multi-currency support
- [ ] Scheduled transfers
- [ ] Transaction reversal capability

## License

This project is proprietary software. All rights reserved.

## Contact

For questions or issues, please contact the development team.
