package model

import "time"

type TransactionType string

const (
	TypeDeposit    TransactionType = "deposit"
	TypeWithdrawal TransactionType = "withdrawal"
	TypeTransfer   TransactionType = "transfer"
)

type TransactionStatus string

const (
	StatusPending   TransactionStatus = "pending"
	StatusCompleted TransactionStatus = "completed"
	StatusFailed    TransactionStatus = "failed"
)

type Currency string

const (
	CurrencyUSD Currency = "USD"
	CurrencyEUR Currency = "EUR"
	CurrencyRUB Currency = "RUB"
)

type Transaction struct {
	ID          string            `json:"id"`
	Type        TransactionType   `json:"type"`
	AccountFrom string            `json:"account_from,omitempty"`
	AccountTo   string            `json:"account_to"`
	Amount      float64           `json:"amount"`
	Currency    Currency          `json:"currency"`
	Description string            `json:"description,omitempty"`
	Status      TransactionStatus `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
}

func (t *Transaction) Validate() error {
	if t.Amount <= 0 {
		return ErrInvalidAmount
	}

	if !isValidCurrency(t.Currency) {
		return ErrInvalidCurrency
	}

	if !isValidType(t.Type) {
		return ErrInvalidType
	}

	if t.AccountTo == "" {
		return ErrMissingAccountTo
	}

	if t.Type == TypeTransfer && t.AccountFrom == "" {
		return ErrMissingAccountFrom
	}

	return nil
}

func isValidCurrency(c Currency) bool {
	switch c {
	case CurrencyUSD, CurrencyEUR, CurrencyRUB:
		return true
	default:
		return false
	}
}

func isValidType(t TransactionType) bool {
	switch t {
	case TypeDeposit, TypeWithdrawal, TypeTransfer:
		return true
	default:
		return false
	}
}
