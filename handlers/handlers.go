package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"transfers-system/database"
	"transfers-system/models"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	db *database.DB
	log *log.Logger
}

// New creates a new Handler
func New(db *database.DB, logger *log.Logger) *Handler {
	return &Handler{
		db:  db,
		log: logger,
	}
}

// writeJSON writes a JSON response to the response writer
func (h *Handler) writeJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		h.log.Printf("failed to encode response: %v", err)
	}
}

// writeError writes an error response
func (h *Handler) writeError(w http.ResponseWriter, statusCode int, message string) {
	h.writeJSON(w, statusCode, models.ErrorResponse{Error: message})
}

// CreateAccount handles POST /accounts
func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "failed to read request body")
		return
	}
	defer r.Body.Close()

	var req models.CreateAccountRequest
	if err := json.Unmarshal(body, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	// Validate input
	if req.AccountID <= 0 {
		h.writeError(w, http.StatusBadRequest, "account_id must be positive")
		return
	}

	if req.InitialBalance == "" {
		h.writeError(w, http.StatusBadRequest, "initial_balance is required")
		return
	}

	// Create account
	if err := h.db.CreateAccount(req.AccountID, req.InitialBalance); err != nil {
		h.log.Printf("failed to create account: %v", err)
		h.writeError(w, http.StatusConflict, err.Error())
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// GetAccount handles GET /accounts/{account_id}
func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountIDStr := vars["account_id"]

	accountID, err := strconv.ParseInt(accountIDStr, 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid account_id")
		return
	}

	account, err := h.db.GetAccount(accountID)
	if err != nil {
		h.log.Printf("failed to get account: %v", err)
		h.writeError(w, http.StatusNotFound, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, account)
}

// SubmitTransaction handles POST /transactions
func (h *Handler) SubmitTransaction(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "failed to read request body")
		return
	}
	defer r.Body.Close()

	var req models.TransactionRequest
	if err := json.Unmarshal(body, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	// Validate input
	if req.SourceAccountID <= 0 || req.DestinationAccountID <= 0 {
		h.writeError(w, http.StatusBadRequest, "account IDs must be positive")
		return
	}

	if req.SourceAccountID == req.DestinationAccountID {
		h.writeError(w, http.StatusBadRequest, "source and destination accounts must be different")
		return
	}

	if req.Amount == "" {
		h.writeError(w, http.StatusBadRequest, "amount is required")
		return
	}

	// Process transaction
	if err := h.db.ProcessTransaction(req.SourceAccountID, req.DestinationAccountID, req.Amount); err != nil {
		h.log.Printf("failed to process transaction: %v", err)

		// Determine appropriate status code based on error
		statusCode := http.StatusInternalServerError
		if err.Error() == "insufficient balance: have "+
			""+req.Amount+", need "+req.Amount {
			statusCode = http.StatusBadRequest
		}

		h.writeError(w, statusCode, err.Error())
		return
	}

	h.writeJSON(w, http.StatusCreated, models.SuccessResponse{
		Message: "transaction processed successfully",
	})
}

// Health handles GET /health
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}
