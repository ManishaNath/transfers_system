# Architecture and Design Documentation

## System Overview

The Internal Transfers System is designed as a RESTful HTTP API service that manages financial transactions between accounts. The system ensures data consistency and integrity through a combination of database transactions, row-level locking, and mutex-based serialization.

## Architecture Layers

### 1. HTTP Handler Layer (`handlers/handlers.go`)

Responsible for:
- Receiving HTTP requests
- Parsing JSON request bodies
- Input validation
- Calling business logic
- Formatting JSON responses
- Error handling and status codes

**Key Components:**
- `Handler` struct: Contains dependencies (database, logger)
- `CreateAccount()`: POST /accounts handler
- `GetAccount()`: GET /accounts/{account_id} handler
- `SubmitTransaction()`: POST /transactions handler
- Helper methods for JSON encoding/decoding

### 2. Database Layer (`database/db.go`)

Responsible for:
- Database connection management
- ACID transaction handling
- Query execution
- Data persistence

**Key Components:**
- `DB` struct: Wraps database connection and mutex
- `InitSchema()`: Creates tables and indexes
- `CreateAccount()`: Inserts new account
- `GetAccount()`: Queries account details
- `ProcessTransaction()`: Atomic fund transfer
- `GetTransactionHistory()`: Retrieves past transactions

### 3. Domain Models (`models/models.go`)

Defines data structures:
- `Account`: Account entity with ID and balance
- `Transaction`: Transaction record
- Request/Response DTOs for API contracts

## Data Flow

### Account Creation Flow
```
HTTP Request (POST /accounts)
    ↓
Handler.CreateAccount() - Validates input
    ↓
DB.CreateAccount() - Inserts into PostgreSQL
    ↓
HTTP Response (201 Created or 400/409)
```

### Transaction Processing Flow
```
HTTP Request (POST /transactions)
    ↓
Handler.SubmitTransaction() - Validates input
    ↓
DB.ProcessTransaction()
    ├─ Acquires Mutex (serializes concurrent transactions)
    ├─ Begins Database Transaction
    ├─ Validates both accounts exist
    ├─ Checks source balance
    ├─ Locks source account (FOR UPDATE)
    ├─ Decrements source balance
    ├─ Locks destination account (FOR UPDATE)
    ├─ Increments destination balance
    ├─ Records transaction in log
    └─ Commits transaction
    ↓
HTTP Response (201 Created or 400/500)
```

## Concurrency Control

### Mutex-Based Serialization

All transaction processing is serialized using a `sync.Mutex` at the database layer. This ensures:

1. **Sequential Execution**: Only one transaction is processed at a time
2. **Consistency**: No race conditions or dirty reads
3. **Atomicity**: Either all database operations succeed or all rollback

**Trade-off**: Reduces throughput but guarantees correctness

### Row-Level Locking

PostgreSQL's `SELECT ... FOR UPDATE` provides row-level locks:

1. **Prevents Lost Updates**: Locks are held until transaction commits
2. **Ensures Isolation**: Read uncommitted changes from other transactions
3. **Deadlock Prevention**: Always lock in consistent order (source before destination)

### Isolation Levels

The system uses PostgreSQL's default `READ COMMITTED` isolation level, combined with explicit locking to achieve `SERIALIZABLE` semantics for transaction processing.

## Database Schema

### Accounts Table
```sql
CREATE TABLE accounts (
    account_id BIGINT PRIMARY KEY,
    balance NUMERIC(20, 8) NOT NULL,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

**Decisions:**
- `NUMERIC(20, 8)`: Preserves decimal precision (8 digits after decimal point)
- `BIGINT`: Supports large account IDs
- Timestamp columns: For audit trail

### Transactions Table
```sql
CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    source_account_id BIGINT REFERENCES accounts,
    destination_account_id BIGINT REFERENCES accounts,
    amount NUMERIC(20, 8),
    status VARCHAR(20),
    created_at TIMESTAMP
);
```

**Decisions:**
- Foreign key constraints: Enforce referential integrity
- Status field: For future transaction state tracking
- Timestamp: Maintain chronological order

## Error Handling Strategy

### Validation Errors (4xx)
- Invalid input format
- Missing required fields
- Business logic violations (same source/destination)
- Insufficient balance

**Response Code:** 400 Bad Request

### Resource Not Found (4xx)
- Account doesn't exist

**Response Code:** 404 Not Found

### Conflict Errors (4xx)
- Account already exists

**Response Code:** 409 Conflict

### Server Errors (5xx)
- Database connection failures
- Unexpected exceptions
- Transaction rollback failures

**Response Code:** 500 Internal Server Error

## Security Considerations

### SQL Injection Prevention
All queries use parameterized statements:
```go
// Safe: Uses parameterized placeholder
db.conn.Exec("UPDATE accounts SET balance = $1 WHERE account_id = $2", amount, accountID)

// Unsafe: String concatenation (NOT USED)
// db.conn.Exec("UPDATE accounts SET balance = " + amount + " WHERE account_id = " + accountID)
```

### Input Validation
- Type checking (account IDs must be positive integers)
- Format validation (amounts must be valid decimal numbers)
- Business logic validation (balance must be non-negative)

### Database Access Control
In production:
- Use dedicated database user with minimal permissions
- Implement principle of least privilege
- Use SSL/TLS for database connections
- Regularly audit database logs

## Performance Optimization

### Index Strategy
```sql
CREATE INDEX idx_transactions_source ON transactions(source_account_id);
CREATE INDEX idx_transactions_destination ON transactions(destination_account_id);
```

Enables fast lookups by account ID for transaction history queries.

### Connection Pooling
```go
conn.SetMaxOpenConns(25)  // Limit concurrent connections
conn.SetMaxIdleConns(5)   // Reuse idle connections
```

Balances resource usage with performance.

### Lock Contention
The mutex serializes transactions, which:
- **Pros:** Eliminates race conditions, easy to reason about
- **Cons:** Limits concurrent throughput

For very high throughput systems, consider:
- Optimistic locking with version numbers
- Partition accounts by range to reduce lock contention
- Read replicas for balance queries

## Testing Strategy

### Unit Tests
- Individual function tests with mock data
- Error case validation
- Input validation verification

### Integration Tests
- Full request/response cycle
- Database persistence validation
- Transaction consistency verification

### Benchmark Tests
- Transaction processing performance
- Concurrent request handling
- Memory usage profiling

## Deployment Considerations

### Environment Configuration
All settings configurable via environment variables:
```bash
DB_HOST=prod-db.example.com
DB_PORT=5432
DB_USER=app_user
DB_PASSWORD=secret
DB_NAME=transfers_prod
PORT=8080
```

### Monitoring
Key metrics to monitor:
- API response times (p50, p95, p99)
- Transaction success rate
- Error rate by type
- Database connection pool utilization
- Transaction throughput (tx/sec)

### Scaling Strategy

**Vertical Scaling (Single Instance)**
- Increase server resources
- Optimize database queries
- Increase connection pool size

**Horizontal Scaling (Multiple Instances)**
- Use load balancer
- Requires distributed transaction handling
- Consider eventual consistency model

**Database Scaling**
- Read replicas for balance queries
- Primary-replica replication
- Sharding by account range

## Future Improvements

1. **Idempotency**: Add idempotent keys to prevent duplicate transactions
2. **Webhooks**: Notify subscribers of large transactions
3. **Analytics**: Track transaction patterns and anomalies
4. **Rate Limiting**: Prevent abuse
5. **Audit Logging**: Enhanced audit trail with user tracking
6. **Consensus Protocol**: For distributed transactions
