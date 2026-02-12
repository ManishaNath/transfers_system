package models

// Account represents a user account with its ID and balance
type Account struct {
	AccountID int64  `json:"account_id"`
	Balance   string `json:"balance"`
}

// Transaction represents a transfer between two accounts
type Transaction struct {
	ID                   int64  `json:"id"`
	SourceAccountID      int64  `json:"source_account_id"`
	DestinationAccountID int64  `json:"destination_account_id"`
	Amount               string `json:"amount"`
	Timestamp            string `json:"timestamp"`
	Status               string `json:"status"`
}

// CreateAccountRequest represents the request body for account creation
type CreateAccountRequest struct {
	AccountID      int64  `json:"account_id"`
	InitialBalance string `json:"initial_balance"`
}

// TransactionRequest represents the request body for transaction submission
type TransactionRequest struct {
	SourceAccountID      int64  `json:"source_account_id"`
	DestinationAccountID int64  `json:"destination_account_id"`
	Amount               string `json:"amount"`
}

// ErrorResponse represents an error response to the client
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse represents a generic success response
type SuccessResponse struct {
	Message string `json:"message,omitempty"`
}
