package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"transfers-system/database"
	"transfers-system/handlers"
	"transfers-system/models"
)

// TestDatabase is a wrapper for testing database operations
type TestDatabase struct {
	*database.DB
}

// setupTestDB creates an in-memory test database
func setupTestDB(t *testing.T) *database.DB {
	// For integration tests, you would use a test PostgreSQL instance
	// This is a placeholder for the testing setup
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=transfers_test sslmode=disable"
	db, err := database.New(dsn)
	if err != nil {
		t.Skipf("Skipping test: could not connect to test database: %v", err)
	}
	return db
}

// setupTestRouter creates a router with test handlers
func setupTestRouter(db *database.DB) *mux.Router {
	router := mux.NewRouter()
	h := handlers.New(db, nil)

	router.HandleFunc("/health", h.Health).Methods(http.MethodGet)
	router.HandleFunc("/accounts", h.CreateAccount).Methods(http.MethodPost)
	router.HandleFunc("/accounts/{account_id}", h.GetAccount).Methods(http.MethodGet)
	router.HandleFunc("/transactions", h.SubmitTransaction).Methods(http.MethodPost)

	return router
}

// Test account creation with valid data
func TestCreateAccountValid(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	router := setupTestRouter(db)

	payload := models.CreateAccountRequest{
		AccountID:      12345,
		InitialBalance: "1000.50",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewReader(body))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
}

// Test account creation with invalid balance
func TestCreateAccountInvalidBalance(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	router := setupTestRouter(db)

	payload := models.CreateAccountRequest{
		AccountID:      12345,
		InitialBalance: "invalid",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewReader(body))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("expected error status, got %d", w.Code)
	}
}

// Test get account
func TestGetAccount(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	router := setupTestRouter(db)

	// Create account first
	db.CreateAccount(99999, "500.00")

	req := httptest.NewRequest(http.MethodGet, "/accounts/99999", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var account models.Account
	json.NewDecoder(w.Body).Decode(&account)

	if account.AccountID != 99999 {
		t.Errorf("expected account ID 99999, got %d", account.AccountID)
	}
	if account.Balance != "500.00" {
		t.Errorf("expected balance 500.00, got %s", account.Balance)
	}
}

// Test get non-existent account
func TestGetAccountNotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	router := setupTestRouter(db)

	req := httptest.NewRequest(http.MethodGet, "/accounts/999999999", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

// Test transaction with sufficient balance
func TestTransactionValid(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	router := setupTestRouter(db)

	// Create accounts
	db.CreateAccount(100001, "1000.00")
	db.CreateAccount(100002, "500.00")

	payload := models.TransactionRequest{
		SourceAccountID:      100001,
		DestinationAccountID: 100002,
		Amount:               "100.00",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewReader(body))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
		t.Logf("Response body: %s", w.Body.String())
	}

	// Verify balances
	source, _ := db.GetAccount(100001)
	dest, _ := db.GetAccount(100002)

	if source.Balance != "900.00" {
		t.Errorf("expected source balance 900.00, got %s", source.Balance)
	}
	if dest.Balance != "600.00" {
		t.Errorf("expected destination balance 600.00, got %s", dest.Balance)
	}
}

// Test transaction with insufficient balance
func TestTransactionInsufficientBalance(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	router := setupTestRouter(db)

	// Create accounts
	db.CreateAccount(200001, "100.00")
	db.CreateAccount(200002, "500.00")

	payload := models.TransactionRequest{
		SourceAccountID:      200001,
		DestinationAccountID: 200002,
		Amount:               "500.00",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewReader(body))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError && w.Code != http.StatusBadRequest {
		t.Errorf("expected error status, got %d", w.Code)
	}
}

// Test transaction with same source and destination
func TestTransactionSameAccount(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	router := setupTestRouter(db)

	// Create account
	db.CreateAccount(300001, "1000.00")

	payload := models.TransactionRequest{
		SourceAccountID:      300001,
		DestinationAccountID: 300001,
		Amount:               "100.00",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewReader(body))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// Test health endpoint
func TestHealth(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	router := setupTestRouter(db)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)

	if response["status"] != "ok" {
		t.Errorf("expected status 'ok', got %s", response["status"])
	}
}

// Benchmark transaction processing
func BenchmarkProcessTransaction(b *testing.B) {
	db := setupTestDB(&testing.T{})
	defer db.Close()

	// Setup
	db.CreateAccount(400001, "100000.00")
	db.CreateAccount(400002, "0.00")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		amount := fmt.Sprintf("%d.00", (i % 100) + 1)
		db.ProcessTransaction(400001, 400002, amount)
	}
}
