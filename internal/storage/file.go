package storage

import (
	"context"
	"encoding/json"
	"os"
	"sync"

	"github.com/ShokhruhbekGaniev/transaction-logger/internal/model"
)

type FileStorage struct {
	filePath string
	mu       sync.RWMutex
	data     []*model.Transaction
}

func NewFileStorage(filePath string) (*FileStorage, error) {
	fs := &FileStorage{
		filePath: filePath,
		data:     make([]*model.Transaction, 0),
	}

	if err := fs.load(); err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
	}

	return fs, nil
}

func (fs *FileStorage) Save(ctx context.Context, tx *model.Transaction) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	fs.data = append(fs.data, tx)
	return fs.save()
}

func (fs *FileStorage) GetByID(ctx context.Context, id string) (*model.Transaction, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	for _, tx := range fs.data {
		if tx.ID == id {
			return tx, nil
		}
	}

	return nil, ErrNotFound
}

func (fs *FileStorage) List(ctx context.Context, filter Filter) ([]*model.Transaction, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	result := make([]*model.Transaction, 0)

	for _, tx := range fs.data {
		if fs.matchesFilter(tx, filter) {
			result = append(result, tx)
		}
	}

	return result, nil
}

func (fs *FileStorage) matchesFilter(tx *model.Transaction, f Filter) bool {
	if f.AccountID != "" {
		if tx.AccountFrom != f.AccountID && tx.AccountTo != f.AccountID {
			return false
		}
	}

	if f.Type != "" && string(tx.Type) != f.Type {
		return false
	}

	if f.Status != "" && string(tx.Status) != f.Status {
		return false
	}

	if !f.FromDate.IsZero() && tx.CreatedAt.Before(f.FromDate) {
		return false
	}

	if !f.ToDate.IsZero() && tx.CreatedAt.After(f.ToDate) {
		return false
	}

	return true
}

func (fs *FileStorage) load() error {
	fileData, err := os.ReadFile(fs.filePath)
	if err != nil {
		return err
	}

	if len(fileData) == 0 {
		fs.data = make([]*model.Transaction, 0)
		return nil
	}

	return json.Unmarshal(fileData, &fs.data)
}

func (fs *FileStorage) save() error {
	fileData, err := json.MarshalIndent(fs.data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(fs.filePath, fileData, 0644)
}
