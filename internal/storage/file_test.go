package storage

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ShokhruhbekGaniev/transaction-logger/internal/model"
)

func createTestStorage(t *testing.T) (*FileStorage, func()) {
	tmpFile, err := os.CreateTemp("", "test_transactions_*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()

	storage, err := NewFileStorage(tmpFile.Name())
	if err != nil {
		os.Remove(tmpFile.Name())
		t.Fatalf("failed to create storage: %v", err)
	}

	cleanup := func() {
		os.Remove(tmpFile.Name())
	}

	return storage, cleanup
}

func createTestTransaction(id string) *model.Transaction {
	return &model.Transaction{
		ID:        id,
		Type:      model.TypeDeposit,
		AccountTo: "ACC001",
		Amount:    100.50,
		Currency:  model.CurrencyUSD,
		Status:    model.StatusCompleted,
		CreatedAt: time.Now(),
	}
}

func TestFileStorage_Save(t *testing.T) {
	storage, cleanup := createTestStorage(t)
	defer cleanup()

	ctx := context.Background()
	tx := createTestTransaction("tx-001")

	err := storage.Save(ctx, tx)
	if err != nil {
		t.Errorf("Save() error = %v", err)
	}

	saved, err := storage.GetByID(ctx, "tx-001")
	if err != nil {
		t.Errorf("GetByID() error = %v", err)
	}

	if saved.ID != tx.ID {
		t.Errorf("GetByID() got ID = %v, want %v", saved.ID, tx.ID)
	}

	if saved.Amount != tx.Amount {
		t.Errorf("GetByID() got Amount = %v, want %v", saved.Amount, tx.Amount)
	}
}

func TestFileStorage_GetByID_NotFound(t *testing.T) {
	storage, cleanup := createTestStorage(t)
	defer cleanup()

	ctx := context.Background()

	_, err := storage.GetByID(ctx, "non-existent")

	if err != ErrNotFound {
		t.Errorf("GetByID() error = %v, want ErrNotFound", err)
	}
}

func TestFileStorage_List_NoFilter(t *testing.T) {
	storage, cleanup := createTestStorage(t)
	defer cleanup()

	ctx := context.Background()

	storage.Save(ctx, createTestTransaction("tx-001"))
	storage.Save(ctx, createTestTransaction("tx-002"))
	storage.Save(ctx, createTestTransaction("tx-003"))

	result, err := storage.List(ctx, Filter{})
	if err != nil {
		t.Errorf("List() error = %v", err)
	}

	if len(result) != 3 {
		t.Errorf("List() got %d transactions, want 3", len(result))
	}
}

func TestFileStorage_List_FilterByAccountID(t *testing.T) {
	storage, cleanup := createTestStorage(t)
	defer cleanup()

	ctx := context.Background()

	tx1 := createTestTransaction("tx-001")
	tx1.AccountTo = "ACC001"

	tx2 := createTestTransaction("tx-002")
	tx2.AccountTo = "ACC002"

	tx3 := createTestTransaction("tx-003")
	tx3.AccountFrom = "ACC001"
	tx3.AccountTo = "ACC003"

	storage.Save(ctx, tx1)
	storage.Save(ctx, tx2)
	storage.Save(ctx, tx3)

	result, err := storage.List(ctx, Filter{AccountID: "ACC001"})
	if err != nil {
		t.Errorf("List() error = %v", err)
	}

	if len(result) != 2 {
		t.Errorf("List() got %d transactions, want 2", len(result))
	}
}

func TestFileStorage_List_FilterByType(t *testing.T) {
	storage, cleanup := createTestStorage(t)
	defer cleanup()

	ctx := context.Background()

	tx1 := createTestTransaction("tx-001")
	tx1.Type = model.TypeDeposit

	tx2 := createTestTransaction("tx-002")
	tx2.Type = model.TypeWithdrawal

	storage.Save(ctx, tx1)
	storage.Save(ctx, tx2)

	result, err := storage.List(ctx, Filter{Type: "deposit"})
	if err != nil {
		t.Errorf("List() error = %v", err)
	}

	if len(result) != 1 {
		t.Errorf("List() got %d transactions, want 1", len(result))
	}

	if result[0].Type != model.TypeDeposit {
		t.Errorf("List() got type = %v, want deposit", result[0].Type)
	}
}

func TestFileStorage_Persistence(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test_persistence_*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	ctx := context.Background()

	storage1, err := NewFileStorage(tmpFile.Name())
	if err != nil {
		t.Fatalf("failed to create storage: %v", err)
	}

	tx := createTestTransaction("tx-persist")
	storage1.Save(ctx, tx)

	storage2, err := NewFileStorage(tmpFile.Name())
	if err != nil {
		t.Fatalf("failed to create storage2: %v", err)
	}

	loaded, err := storage2.GetByID(ctx, "tx-persist")
	if err != nil {
		t.Errorf("GetByID() error = %v", err)
	}

	if loaded.ID != tx.ID {
		t.Errorf("Persistence failed: got ID = %v, want %v", loaded.ID, tx.ID)
	}
}
