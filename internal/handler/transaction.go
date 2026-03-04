package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/ShokhruhbekGaniev/transaction-logger/internal/model"
	"github.com/ShokhruhbekGaniev/transaction-logger/internal/storage"
)

type Service interface {
	Create(ctx context.Context, tx *model.Transaction) (*model.Transaction, error)
	GetByID(ctx context.Context, id string) (*model.Transaction, error)
	List(ctx context.Context, filter storage.Filter) ([]*model.Transaction, error)
	CalculateBalance(ctx context.Context, accountID string) (float64, error)
}

type TransactionHandler struct {
	service Service
}

func NewTransactionHandler(s Service) *TransactionHandler {
	return &TransactionHandler{service: s}
}

func (h *TransactionHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{"data": data})
}

func (h *TransactionHandler) writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func isValidationError(err error) bool {
	return errors.Is(err, model.ErrInvalidAmount) ||
		errors.Is(err, model.ErrInvalidCurrency) ||
		errors.Is(err, model.ErrInvalidType) ||
		errors.Is(err, model.ErrMissingAccountTo) ||
		errors.Is(err, model.ErrMissingAccountFrom)
}

func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var tx model.Transaction

	if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	result, err := h.service.Create(r.Context(), &tx)
	if err != nil {
		if isValidationError(err) {
			h.writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		log.Printf("ERROR: service.Create: %v", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.writeJSON(w, http.StatusCreated, result)
}

func (h *TransactionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "missing transaction id")
		return
	}

	tx, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			h.writeError(w, http.StatusNotFound, "transaction not found")
			return
		}
		log.Printf("ERROR: service.GetByID: %v", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.writeJSON(w, http.StatusOK, tx)
}

func (h *TransactionHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	filter := storage.Filter{
		AccountID: query.Get("account_id"),
		Type:      query.Get("type"),
		Status:    query.Get("status"),
	}

	if fromDate := query.Get("from_date"); fromDate != "" {
		t, err := time.Parse(time.RFC3339, fromDate)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid from_date format, use ISO 8601")
			return
		}
		filter.FromDate = t
	}

	if toDate := query.Get("to_date"); toDate != "" {
		t, err := time.Parse(time.RFC3339, toDate)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid to_date format, use ISO 8601")
			return
		}
		filter.ToDate = t
	}

	transactions, err := h.service.List(r.Context(), filter)
	if err != nil {
		log.Printf("ERROR: service.List: %v", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.writeJSON(w, http.StatusOK, transactions)
}

type BalanceResponse struct {
	AccountID string  `json:"account_id"`
	Balance   float64 `json:"balance"`
}

func (h *TransactionHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	accountID := r.PathValue("account_id")
	if accountID == "" {
		h.writeError(w, http.StatusBadRequest, "missing account_id")
		return
	}

	balance, err := h.service.CalculateBalance(r.Context(), accountID)
	if err != nil {
		log.Printf("ERROR: service.CalculateBalance: %v", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.writeJSON(w, http.StatusOK, BalanceResponse{
		AccountID: accountID,
		Balance:   balance,
	})
}
