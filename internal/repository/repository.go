package repository

import "github.com/tyler-katsha/bank-management-system-go/internal/domain"

type BankRepository interface{
	CreateAccount(acc *domain.Account) error
	GetAccount(accId string) (*domain.Account,error)
	ListAccounts() ([]*domain.Account, error)
	Deposit(accId string, amountCents int64) error
	Withdraw(accId string, amountCents int64) error
	Transfer(fromId string,toId string, amountCents int64) error
	GetTransactions(accId string) ([]*domain.Transaction,error)
}