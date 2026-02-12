package database

import (
	"database/sql"
	"fmt"
	"math/big"
	"sync"

	_ "github.com/lib/pq"
	"transfers-system/models"
)

// DB encapsulates database operations
type DB struct {
	conn *sql.DB
	mu   *sync.Mutex // Mutex for serializing transactions
}

// New creates a new database connection
func New(dsn string) (*DB, error) {
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test the connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(5)

	return &DB{
		conn: conn,
		mu:   &sync.Mutex{},
	}, nil
}

// Close closes the database connection
func (d *DB) Close() error {
	return d.conn.Close()
}

// InitSchema creates the necessary database tables
func (d *DB) InitSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS accounts (
		account_id BIGINT PRIMARY KEY,
		balance NUMERIC(20, 8) NOT NULL DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS transactions (
		id SERIAL PRIMARY KEY,
		source_account_id BIGINT NOT NULL REFERENCES accounts(account_id),
		destination_account_id BIGINT NOT NULL REFERENCES accounts(account_id),
		amount NUMERIC(20, 8) NOT NULL,
		status VARCHAR(20) DEFAULT 'completed',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_transactions_source ON transactions(source_account_id);
	CREATE INDEX IF NOT EXISTS idx_transactions_destination ON transactions(destination_account_id);
	`

	_, err := d.conn.Exec(schema)
	return err
}

// CreateAccount creates a new account with the specified balance
func (d *DB) CreateAccount(accountID int64, initialBalance string) error {
	// Validate balance format
	if _, ok := new(big.Float).SetString(initialBalance); !ok {
		return fmt.Errorf("invalid balance format: %s", initialBalance)
	}

	query := `
	INSERT INTO accounts (account_id, balance)
	VALUES ($1, $2)
	ON CONFLICT (account_id) DO NOTHING
	`

	result, err := d.conn.Exec(query, accountID, initialBalance)
	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("account %d already exists", accountID)
	}

	return nil
}

// GetAccount retrieves an account by ID
func (d *DB) GetAccount(accountID int64) (*models.Account, error) {
	query := `SELECT account_id, balance FROM accounts WHERE account_id = $1`

	var account models.Account
	err := d.conn.QueryRow(query, accountID).Scan(&account.AccountID, &account.Balance)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("account %d not found", accountID)
		}
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	return &account, nil
}

// ProcessTransaction transfers funds between two accounts with ACID guarantees
func (d *DB) ProcessTransaction(sourceID int64, destinationID int64, amount string) error {
	// Serialize transaction processing to ensure consistency
	d.mu.Lock()
	defer d.mu.Unlock()

	// Validate amount
	amountBig, ok := new(big.Float).SetString(amount)
	if !ok {
		return fmt.Errorf("invalid amount format: %s", amount)
	}

	// Check amount is positive
	if amountBig.Cmp(big.NewFloat(0)) <= 0 {
		return fmt.Errorf("amount must be positive")
	}

	// Start transaction
	tx, err := d.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Verify both accounts exist
	var sourceExists, destExists bool
	err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM accounts WHERE account_id = $1)`, sourceID).
		Scan(&sourceExists)
	if err != nil {
		return fmt.Errorf("failed to check source account: %w", err)
	}

	err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM accounts WHERE account_id = $1)`, destinationID).
		Scan(&destExists)
	if err != nil {
		return fmt.Errorf("failed to check destination account: %w", err)
	}

	if !sourceExists || !destExists {
		return fmt.Errorf("source or destination account not found")
	}

	// Check source account has sufficient balance
	var balance string
	err = tx.QueryRow(`SELECT balance FROM accounts WHERE account_id = $1 FOR UPDATE`, sourceID).
		Scan(&balance)
	if err != nil {
		return fmt.Errorf("failed to get source balance: %w", err)
	}

	sourceBal := new(big.Float)
	sourceBal.SetString(balance)

	if sourceBal.Cmp(amountBig) < 0 {
		return fmt.Errorf("insufficient balance: have %s, need %s", balance, amount)
	}

	// Deduct from source account
	_, err = tx.Exec(`
		UPDATE accounts
		SET balance = balance - $1, updated_at = CURRENT_TIMESTAMP
		WHERE account_id = $2
	`, amount, sourceID)
	if err != nil {
		return fmt.Errorf("failed to deduct from source: %w", err)
	}

	// Lock destination for update
	_, err = tx.Exec(`SELECT 1 FROM accounts WHERE account_id = $1 FOR UPDATE`, destinationID)
	if err != nil {
		return fmt.Errorf("failed to lock destination: %w", err)
	}

	// Add to destination account
	_, err = tx.Exec(`
		UPDATE accounts
		SET balance = balance + $1, updated_at = CURRENT_TIMESTAMP
		WHERE account_id = $2
	`, amount, destinationID)
	if err != nil {
		return fmt.Errorf("failed to add to destination: %w", err)
	}

	// Record transaction
	_, err = tx.Exec(`
		INSERT INTO transactions (source_account_id, destination_account_id, amount, status)
		VALUES ($1, $2, $3, 'completed')
	`, sourceID, destinationID, amount)
	if err != nil {
		return fmt.Errorf("failed to record transaction: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetTransactionHistory retrieves transaction history for an account
func (d *DB) GetTransactionHistory(accountID int64, limit int) ([]models.Transaction, error) {
	query := `
	SELECT id, source_account_id, destination_account_id, amount, status, created_at
	FROM transactions
	WHERE source_account_id = $1 OR destination_account_id = $1
	ORDER BY created_at DESC
	LIMIT $2
	`

	rows, err := d.conn.Query(query, accountID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query transactions: %w", err)
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.SourceAccountID, &t.DestinationAccountID,
			&t.Amount, &t.Status, &t.Timestamp); err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, t)
	}

	return transactions, rows.Err()
}
