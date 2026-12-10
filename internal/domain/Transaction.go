package domain

import "time"

type TransactionType string

const (
	TransactionTypeTransferIn TransactionType = "TRANSFER_IN"
	TransactionTypeTransferOut TransactionType = "TRANSFER_OUT"
	TransactionTypeTransferWithdraw TransactionType = "WITHDRAW"
	TransactionTypeTransferDeposit TransactionType = "DEPOSIT"
)

type Transaction struct {
	ID                string
	AccountID         string
	Type              TransactionType
	AmountCents       int64
	BalanceAfterCents int64
	CounterpartyID    string
	Reference         string
	CreatedAt         time.Time
}