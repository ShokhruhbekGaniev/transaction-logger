package service

import (
	"context"
	"time"

	"github.com/ShokhruhbekGaniev/transaction-logger/internal/model"
	"github.com/ShokhruhbekGaniev/transaction-logger/internal/storage"
	"github.com/google/uuid"
)

type TransactionService struct {
	storage storage.Storage
}

func NewTransactionService(s storage.Storage) *TransactionService {
	return &TransactionService{
		storage: s,
	}
}

func (s *TransactionService) Create(ctx context.Context, tx *model.Transaction) (*model.Transaction, error) {
	if err := tx.Validate(); err != nil {
		return nil, err
	}

	tx.ID = uuid.New().String()
	tx.CreatedAt = time.Now()
	tx.Status = model.StatusCompleted

	if err := s.storage.Save(ctx, tx); err != nil {
		return nil, err
	}

	return tx, nil
}

func (s *TransactionService) GetByID(ctx context.Context, id string) (*model.Transaction, error) {
	return s.storage.GetByID(ctx, id)
}

func (s *TransactionService) List(ctx context.Context, filter storage.Filter) ([]*model.Transaction, error) {
	return s.storage.List(ctx, filter)
}

func (s *TransactionService) CalculateBalance(ctx context.Context, accountID string) (float64, error) {
	filter := storage.Filter{
		AccountID: accountID,
	}

	transactions, err := s.storage.List(ctx, filter)
	if err != nil {
		return 0, err
	}

	var balance float64

	for _, tx := range transactions {
		if tx.Status != model.StatusCompleted {
			continue
		}

		switch tx.Type {
		case model.TypeDeposit:
			if tx.AccountTo == accountID {
				balance += tx.Amount
			}

		case model.TypeWithdrawal:
			if tx.AccountTo == accountID {
				balance -= tx.Amount
			}

		case model.TypeTransfer:
			if tx.AccountFrom == accountID {
				balance -= tx.Amount
			}
			if tx.AccountTo == accountID {
				balance += tx.Amount
			}
		}
	}

	return balance, nil
}
