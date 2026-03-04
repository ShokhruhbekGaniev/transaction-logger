package storage

import (
	"context"
	"errors"
	"time"

	"github.com/ShokhruhbekGaniev/transaction-logger/internal/model"
)

var (
	ErrNotFound = errors.New("transaction not found")
)

type Filter struct {
	AccountID string
	Type      string
	Status    string
	FromDate  time.Time
	ToDate    time.Time
}

type Storage interface {
	Save(ctx context.Context, tx *model.Transaction) error
	GetByID(ctx context.Context, id string) (*model.Transaction, error)
	List(ctx context.Context, filter Filter) ([]*model.Transaction, error)
}
