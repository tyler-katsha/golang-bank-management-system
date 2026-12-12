package repository

import (
	"fmt"
	"sync"
	"time"
	"uuid"

	"github.com/tyler-katsha/golang-bank-management-system/internal/domain"
)

type MemoryStorage struct {
	mux          sync.RWMutex
	accounts     map[string]*domain.Account
	transactions map[string]*domain.Transaction
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		accounts:     make(map[string]*domain.Account),
		transactions: make(map[string]*domain.Transaction),
	}
}

func (m *MemoryStorage) CreateAccount(acc *domain.Account) error {
	m.mux.Lock()
	defer m.mux.Unlock()

	if _, exists := m.accounts[acc.ID]; exists {
		return domain.ErrAccountAlreadyExist
	}

	m.accounts[acc.ID] = acc

	return nil
}

func (m *MemoryStorage) GetAccount(accId string) (*domain.Account, error) {

	m.mux.RLock()
	defer m.mux.RUnlock()

	account, exists := m.accounts[accId]

	if !exists {
		return &domain.Account{}, domain.ErrAccountDoesntExist

	}

	return account, nil
}
func (m *MemoryStorage) ListAccounts() ([]*domain.Account, error) {
	m.mux.RLock()

	defer m.mux.RUnlock()

	accounts := make([]*domain.Account, 0, len(m.accounts))

	for _, acc := range m.accounts {
		accounts = append(accounts, acc)
	}

	return accounts, nil
}
func (m *MemoryStorage) Deposit(accId string, amountCents int64) error {
	m.mux.Lock()
	defer m.mux.Unlock()

	account, exists := m.accounts[accId]
	if !exists {
		return domain.ErrAccountDoesntExist
	}
	account.BalanceCents += amountCents

	depositRef := fmt.Sprintf("Deposit amount %d to account %s", amountCents, account.AccountNumber)
	transaction := domain.Transaction{
		ID:                uuid.New().String(),
		AccountID:         account.AccountNumber,
		Type:              domain.TransactionTypeTransferDeposit,
		AmountCents:       amountCents,
		BalanceAfterCents: account.BalanceCents,
		CounterpartyID:    "",
		Reference:         depositRef,
		CreatedAt:         time.Now(),
	}

	if _, exists := m.transactions[transaction.ID]; exists {
		return domain.ErrTransactionAlreadyExist
	}

	m.transactions[transaction.ID] = &transaction

	return nil
}
func (m *MemoryStorage) Withdraw(accId string, amountCents int64) error {
	m.mux.Lock()
	defer m.mux.Unlock()

	account, exists := m.accounts[accId]
	if !exists {
		return domain.ErrAccountDoesntExist
	}

	if amountCents <= account.BalanceCents {
		account.BalanceCents -= amountCents
	} else {
		return domain.ErrInsuffientFunds
	}

	withdrawRef := fmt.Sprintf("Withdraw amount %d to account %s", amountCents, account.AccountNumber)

	transaction := domain.Transaction{
		ID:                uuid.New().String(),
		AccountID:         account.AccountNumber,
		Type:              domain.TransactionTypeTransferWithdraw,
		AmountCents:       amountCents,
		BalanceAfterCents: account.BalanceCents,
		CounterpartyID:    "",
		Reference:         withdrawRef,
		CreatedAt:         time.Now(),
	}

	if _, exists := m.transactions[transaction.ID]; exists {
		return domain.ErrTransactionAlreadyExist
	}

	m.transactions[transaction.ID] = &transaction

	return nil
}
func (m *MemoryStorage) Transfer(fromId string, toId string, amountCents int64) error {
	m.mux.Lock()
	defer m.mux.Unlock()

	fromAccount, exists := m.accounts[fromId]
	if !exists {
		return domain.ErrAccountDoesntExist
	}

	toAccount, exists := m.accounts[fromId]
	if !exists {
		return domain.ErrAccountDoesntExist
	}

	if amountCents <= fromAccount.BalanceCents {
		fromAccount.BalanceCents -= amountCents
		toAccount.BalanceCents += amountCents
	} else {
		return domain.ErrInsuffientFunds
	}

	transferRefFrom := fmt.Sprintf("Transfer to %s", toAccount.AccountNumber)
	transferRefTo := fmt.Sprintf("Transfer from %s", fromAccount.AccountNumber)

	transactionFrom := domain.Transaction{
		ID:                uuid.New().String(),
		AccountID:         fromAccount.AccountNumber,
		Type:              domain.TransactionTypeTransferOut,
		AmountCents:       amountCents,
		BalanceAfterCents: fromAccount.BalanceCents,
		CounterpartyID:    toAccount.AccountNumber,
		Reference:         transferRefFrom,
		CreatedAt:         time.Now(),
	}

	transactionTo := domain.Transaction{
		ID:                uuid.New().String(),
		AccountID:         toAccount.AccountNumber,
		Type:              domain.TransactionTypeTransferIn,
		AmountCents:       amountCents,
		BalanceAfterCents: toAccount.BalanceCents,
		CounterpartyID:    fromAccount.AccountNumber,
		Reference:         transferRefTo,
		CreatedAt:         time.Now(),
	}

	if _, exists := m.transactions[transactionFrom.ID]; exists {
		return domain.ErrTransactionAlreadyExist
	}

	if _, exists := m.transactions[transactionTo.ID]; exists {
		return domain.ErrTransactionAlreadyExist
	}

	m.transactions[transactionFrom.ID] = &transactionFrom
	m.transactions[transactionTo.ID] = &transactionTo

	return nil
}
func (m *MemoryStorage) GetTransactions(accId string) ([]*domain.Transaction, error) {

	transactions := make([]*domain.Transaction, 0, len(m.transactions))

	for _, trans := range m.transactions {
		if accId == trans.AccountID {
			transactions = append(transactions, trans)
		}
	}

	return transactions, nil
}

func (m *MemoryStorage) DeleteAccount(accId string) error {
	m.mux.Lock()
	defer m.mux.Unlock()

	account, exists := m.accounts[accId]
	if !exists {
		return domain.ErrAccountDoesntExist
	}
	
	delete(m.accounts, accId)

	// Remove associated transactions
	for transID, trans := range m.transactions {
		if trans.AccountID == account.AccountNumber {
			delete(m.transactions, transID)
		}
	}
	return nil
}