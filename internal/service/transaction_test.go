package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ShokhruhbekGaniev/transaction-logger/internal/model"
	"github.com/ShokhruhbekGaniev/transaction-logger/internal/storage"
)

type MockStorage struct {
	transactions map[string]*model.Transaction
	saveError    error
	getError     error
	listError    error
	saveCalled   bool
	getCalled    bool
	listCalled   bool
}

func NewMockStorage() *MockStorage {
	return &MockStorage{
		transactions: make(map[string]*model.Transaction),
	}
}

func (m *MockStorage) Save(ctx context.Context, tx *model.Transaction) error {
	m.saveCalled = true
	if m.saveError != nil {
		return m.saveError
	}
	m.transactions[tx.ID] = tx
	return nil
}

func (m *MockStorage) GetByID(ctx context.Context, id string) (*model.Transaction, error) {
	m.getCalled = true
	if m.getError != nil {
		return nil, m.getError
	}
	tx, ok := m.transactions[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return tx, nil
}

func (m *MockStorage) List(ctx context.Context, filter storage.Filter) ([]*model.Transaction, error) {
	m.listCalled = true
	if m.listError != nil {
		return nil, m.listError
	}

	var result []*model.Transaction
	for _, tx := range m.transactions {
		if filter.AccountID != "" {
			if tx.AccountFrom != filter.AccountID && tx.AccountTo != filter.AccountID {
				continue
			}
		}
		result = append(result, tx)
	}
	return result, nil
}

func TestTransactionService_Create_Success(t *testing.T) {
	mockStorage := NewMockStorage()
	service := NewTransactionService(mockStorage)

	tx := &model.Transaction{
		Type:        model.TypeDeposit,
		AccountTo:   "ACC001",
		Amount:      100.50,
		Currency:    model.CurrencyUSD,
		Description: "Test deposit",
	}

	result, err := service.Create(context.Background(), tx)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.ID == "" {
		t.Error("expected ID to be generated")
	}

	if result.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}

	if result.Status != model.StatusCompleted {
		t.Errorf("expected status %s, got %s", model.StatusCompleted, result.Status)
	}

	if !mockStorage.saveCalled {
		t.Error("expected Save to be called")
	}

	if _, exists := mockStorage.transactions[result.ID]; !exists {
		t.Error("transaction should be saved in storage")
	}
}

func TestTransactionService_Create_ValidationError(t *testing.T) {
	mockStorage := NewMockStorage()
	service := NewTransactionService(mockStorage)

	tx := &model.Transaction{
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    -100,
		Currency:  model.CurrencyUSD,
	}

	result, err := service.Create(context.Background(), tx)

	if err == nil {
		t.Fatal("expected validation error")
	}

	if !errors.Is(err, model.ErrInvalidAmount) {
		t.Errorf("expected ErrInvalidAmount, got %v", err)
	}

	if result != nil {
		t.Error("expected result to be nil on error")
	}

	if mockStorage.saveCalled {
		t.Error("Save should not be called on validation error")
	}
}

func TestTransactionService_Create_StorageError(t *testing.T) {
	mockStorage := NewMockStorage()
	mockStorage.saveError = errors.New("storage unavailable")
	service := NewTransactionService(mockStorage)

	tx := &model.Transaction{
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    100,
		Currency:  model.CurrencyUSD,
	}

	result, err := service.Create(context.Background(), tx)

	if err == nil {
		t.Fatal("expected storage error")
	}

	if result != nil {
		t.Error("expected result to be nil on error")
	}
}

func TestTransactionService_GetByID_Success(t *testing.T) {
	mockStorage := NewMockStorage()
	service := NewTransactionService(mockStorage)

	expectedTx := &model.Transaction{
		ID:        "test-uuid-123",
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    100,
		Currency:  model.CurrencyUSD,
		Status:    model.StatusCompleted,
		CreatedAt: time.Now(),
	}
	mockStorage.transactions[expectedTx.ID] = expectedTx

	result, err := service.GetByID(context.Background(), "test-uuid-123")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.ID != expectedTx.ID {
		t.Errorf("expected ID %s, got %s", expectedTx.ID, result.ID)
	}

	if !mockStorage.getCalled {
		t.Error("expected GetByID to be called on storage")
	}
}

func TestTransactionService_GetByID_NotFound(t *testing.T) {
	mockStorage := NewMockStorage()
	service := NewTransactionService(mockStorage)

	result, err := service.GetByID(context.Background(), "non-existent-id")

	if err == nil {
		t.Fatal("expected not found error")
	}

	if !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}

	if result != nil {
		t.Error("expected result to be nil")
	}
}

func TestTransactionService_List_Success(t *testing.T) {
	mockStorage := NewMockStorage()
	service := NewTransactionService(mockStorage)

	mockStorage.transactions["tx1"] = &model.Transaction{
		ID:        "tx1",
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    100,
		Status:    model.StatusCompleted,
	}
	mockStorage.transactions["tx2"] = &model.Transaction{
		ID:        "tx2",
		Type:      model.TypeWithdrawal,
		AccountTo: "ACC001",
		Amount:    50,
		Status:    model.StatusCompleted,
	}

	result, err := service.List(context.Background(), storage.Filter{})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("expected 2 transactions, got %d", len(result))
	}

	if !mockStorage.listCalled {
		t.Error("expected List to be called on storage")
	}
}

func TestTransactionService_CalculateBalance_Deposit(t *testing.T) {
	mockStorage := NewMockStorage()
	service := NewTransactionService(mockStorage)

	mockStorage.transactions["tx1"] = &model.Transaction{
		ID:        "tx1",
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    100,
		Status:    model.StatusCompleted,
	}
	mockStorage.transactions["tx2"] = &model.Transaction{
		ID:        "tx2",
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    50,
		Status:    model.StatusCompleted,
	}

	balance, err := service.CalculateBalance(context.Background(), "ACC001")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := 150.0
	if balance != expected {
		t.Errorf("expected balance %.2f, got %.2f", expected, balance)
	}
}

func TestTransactionService_CalculateBalance_DepositAndWithdrawal(t *testing.T) {
	mockStorage := NewMockStorage()
	service := NewTransactionService(mockStorage)

	mockStorage.transactions["tx1"] = &model.Transaction{
		ID:        "tx1",
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    200,
		Status:    model.StatusCompleted,
	}
	mockStorage.transactions["tx2"] = &model.Transaction{
		ID:        "tx2",
		Type:      model.TypeWithdrawal,
		AccountTo: "ACC001",
		Amount:    50,
		Status:    model.StatusCompleted,
	}

	balance, err := service.CalculateBalance(context.Background(), "ACC001")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := 150.0
	if balance != expected {
		t.Errorf("expected balance %.2f, got %.2f", expected, balance)
	}
}

func TestTransactionService_CalculateBalance_Transfer(t *testing.T) {
	mockStorage := NewMockStorage()
	service := NewTransactionService(mockStorage)

	mockStorage.transactions["tx1"] = &model.Transaction{
		ID:        "tx1",
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    500,
		Status:    model.StatusCompleted,
	}

	mockStorage.transactions["tx2"] = &model.Transaction{
		ID:          "tx2",
		Type:        model.TypeTransfer,
		AccountFrom: "ACC001",
		AccountTo:   "ACC002",
		Amount:      200,
		Status:      model.StatusCompleted,
	}

	balance1, err := service.CalculateBalance(context.Background(), "ACC001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if balance1 != 300.0 {
		t.Errorf("ACC001: expected balance 300, got %.2f", balance1)
	}

	balance2, err := service.CalculateBalance(context.Background(), "ACC002")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if balance2 != 200.0 {
		t.Errorf("ACC002: expected balance 200, got %.2f", balance2)
	}
}

func TestTransactionService_CalculateBalance_IgnoresPendingTransactions(t *testing.T) {
	mockStorage := NewMockStorage()
	service := NewTransactionService(mockStorage)

	mockStorage.transactions["tx1"] = &model.Transaction{
		ID:        "tx1",
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    100,
		Status:    model.StatusCompleted,
	}

	mockStorage.transactions["tx2"] = &model.Transaction{
		ID:        "tx2",
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    500,
		Status:    model.StatusPending,
	}

	mockStorage.transactions["tx3"] = &model.Transaction{
		ID:        "tx3",
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    1000,
		Status:    model.StatusFailed,
	}

	balance, err := service.CalculateBalance(context.Background(), "ACC001")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := 100.0
	if balance != expected {
		t.Errorf("expected balance %.2f, got %.2f", expected, balance)
	}
}

func TestTransactionService_CalculateBalance_EmptyAccount(t *testing.T) {
	mockStorage := NewMockStorage()
	service := NewTransactionService(mockStorage)

	balance, err := service.CalculateBalance(context.Background(), "NON_EXISTENT")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if balance != 0.0 {
		t.Errorf("expected balance 0, got %.2f", balance)
	}
}
