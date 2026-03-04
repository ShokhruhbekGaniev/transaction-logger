package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ShokhruhbekGaniev/transaction-logger/internal/model"
	"github.com/ShokhruhbekGaniev/transaction-logger/internal/storage"
)

func TestWriteJSON(t *testing.T) {
	rr := httptest.NewRecorder()

	h := &TransactionHandler{}
	h.writeJSON(rr, http.StatusOK, map[string]string{"key": "value"})

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	body := rr.Body.String()
	if body == "" {
		t.Error("expected non-empty body")
	}
}

func TestWriteError(t *testing.T) {
	rr := httptest.NewRecorder()

	h := &TransactionHandler{}
	h.writeError(rr, http.StatusBadRequest, "test error")

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}

	body := rr.Body.String()
	if body == "" {
		t.Error("expected non-empty body")
	}
}

type MockService struct {
	createResult *model.Transaction
	createError  error

	getByIDResult *model.Transaction
	getByIDError  error

	listResult []*model.Transaction
	listError  error

	balanceResult float64
	balanceError  error
}

func (m *MockService) Create(ctx context.Context, tx *model.Transaction) (*model.Transaction, error) {
	if m.createError != nil {
		return nil, m.createError
	}
	if m.createResult != nil {
		return m.createResult, nil
	}
	tx.ID = "test-uuid-123"
	tx.Status = model.StatusCompleted
	return tx, nil
}

func (m *MockService) GetByID(ctx context.Context, id string) (*model.Transaction, error) {
	if m.getByIDError != nil {
		return nil, m.getByIDError
	}
	return m.getByIDResult, nil
}

func (m *MockService) List(ctx context.Context, filter storage.Filter) ([]*model.Transaction, error) {
	if m.listError != nil {
		return nil, m.listError
	}
	return m.listResult, nil
}

func (m *MockService) CalculateBalance(ctx context.Context, accountID string) (float64, error) {
	if m.balanceError != nil {
		return 0, m.balanceError
	}
	return m.balanceResult, nil
}

func TestCreate_Success(t *testing.T) {
	mock := &MockService{}
	h := &TransactionHandler{service: mock}

	body := `{"type":"deposit","account_to":"ACC001","amount":100.50,"currency":"USD"}`
	req := httptest.NewRequest("POST", "/api/v1/transactions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.Create(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d, body: %s", rr.Code, rr.Body.String())
	}
}

func TestCreate_InvalidJSON(t *testing.T) {
	mock := &MockService{}
	h := &TransactionHandler{service: mock}

	body := `{invalid json}`
	req := httptest.NewRequest("POST", "/api/v1/transactions", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	h.Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rr.Code)
	}
}

func TestCreate_ValidationError(t *testing.T) {
	mock := &MockService{
		createError: model.ErrInvalidAmount,
	}
	h := &TransactionHandler{service: mock}

	body := `{"type":"deposit","account_to":"ACC001","amount":-100,"currency":"USD"}`
	req := httptest.NewRequest("POST", "/api/v1/transactions", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	h.Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rr.Code)
	}
}

func TestGetByID_Success(t *testing.T) {
	expected := &model.Transaction{
		ID:        "tx-123",
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    100,
		Currency:  model.CurrencyUSD,
		Status:    model.StatusCompleted,
	}
	mock := &MockService{getByIDResult: expected}
	h := &TransactionHandler{service: mock}

	req := httptest.NewRequest("GET", "/api/v1/transactions/tx-123", nil)
	req.SetPathValue("id", "tx-123")
	rr := httptest.NewRecorder()

	h.GetByID(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	mock := &MockService{getByIDError: storage.ErrNotFound}
	h := &TransactionHandler{service: mock}

	req := httptest.NewRequest("GET", "/api/v1/transactions/non-existent", nil)
	req.SetPathValue("id", "non-existent")
	rr := httptest.NewRecorder()

	h.GetByID(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rr.Code)
	}
}

func TestList_Success(t *testing.T) {
	mock := &MockService{
		listResult: []*model.Transaction{
			{ID: "tx-1", Type: model.TypeDeposit, AccountTo: "ACC001", Amount: 100, Status: model.StatusCompleted},
			{ID: "tx-2", Type: model.TypeWithdrawal, AccountTo: "ACC001", Amount: 50, Status: model.StatusCompleted},
		},
	}
	h := &TransactionHandler{service: mock}

	req := httptest.NewRequest("GET", "/api/v1/transactions", nil)
	rr := httptest.NewRecorder()

	h.List(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestList_WithQueryParams(t *testing.T) {
	mock := &MockService{
		listResult: []*model.Transaction{},
	}
	h := &TransactionHandler{service: mock}

	req := httptest.NewRequest("GET", "/api/v1/transactions?account_id=ACC001&type=deposit&status=completed", nil)
	rr := httptest.NewRecorder()

	h.List(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestList_EmptyResult(t *testing.T) {
	mock := &MockService{
		listResult: []*model.Transaction{},
	}
	h := &TransactionHandler{service: mock}

	req := httptest.NewRequest("GET", "/api/v1/transactions", nil)
	rr := httptest.NewRecorder()

	h.List(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestGetBalance_Success(t *testing.T) {
	mock := &MockService{balanceResult: 150.50}
	h := &TransactionHandler{service: mock}

	req := httptest.NewRequest("GET", "/api/v1/balance/ACC001", nil)
	req.SetPathValue("account_id", "ACC001")
	rr := httptest.NewRecorder()

	h.GetBalance(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestGetBalance_ZeroBalance(t *testing.T) {
	mock := &MockService{balanceResult: 0}
	h := &TransactionHandler{service: mock}

	req := httptest.NewRequest("GET", "/api/v1/balance/NEW_ACC", nil)
	req.SetPathValue("account_id", "NEW_ACC")
	rr := httptest.NewRecorder()

	h.GetBalance(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}
