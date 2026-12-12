package repository

import (
	"database/sql"
	"fmt"
	"time"
	"uuid"

	_ "github.com/lib/pq"
	"github.com/tyler-katsha/golang-bank-management-system/internal/domain"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(connStr string) (*PostgresStorage, error) {
	
	db, err := sql.Open("postgres", connStr)

	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w",err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping db: %w", err)
	}

	InitErr := (&PostgresStorage{db: db}).Init()
	
	if InitErr != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", InitErr)
	}

	return &PostgresStorage{
		db: db,
	}, nil
}

func (p *PostgresStorage) Close() error {
	return p.db.Close()
}

func (p *PostgresStorage) Init() error {
	createAccountsTable := `
	CREATE TABLE IF NOT EXISTS accounts (
		id             TEXT PRIMARY KEY,
		account_number TEXT NOT NULL UNIQUE,
		owner_name     TEXT NOT NULL,
		type           TEXT NOT NULL,
		status         TEXT NOT NULL,
		balance_cents  BIGINT NOT NULL DEFAULT 0,
		currency       VARCHAR(3) NOT NULL,
		created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`

	createTransactionsTable := `
	CREATE TABLE IF NOT EXISTS transactions (
		id                  TEXT PRIMARY KEY,
		account_id          TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		type                TEXT NOT NULL,
		amount_cents        BIGINT NOT NULL,
		balance_after_cents BIGINT NOT NULL,
		counterparty_id     TEXT NOT NULL DEFAULT '',
		reference           TEXT NOT NULL DEFAULT '',
		created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`

	createTransactionsIndex := `
	CREATE INDEX IF NOT EXISTS idx_transactions_account_id
	ON transactions (account_id, created_at DESC);`

	queries := []string{
		createAccountsTable,
		createTransactionsTable,
		createTransactionsIndex,
	}

	for _, query := range queries {
		if _, err := p.db.Exec(query); err != nil {
			return fmt.Errorf("failed to initialize schema: %w", err)
		}
	}

	return nil
}

func (p *PostgresStorage) CreateAccount(acc *domain.Account) error {

	sql := `
	INSERT INTO accounts (id, account_number, owner_name, type, status, balance_cents, currency, created_at, updated_at) 
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := p.db.Exec(sql,acc.ID,acc.AccountNumber,acc.OwnerName,acc.Type,acc.Status,acc.BalanceCents,acc.Currency,acc.CreatedAt,acc.UpdatedAt)
	
	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}

	return nil
}

func (p *PostgresStorage) GetAccount(accId string) (*domain.Account, error) {

	sql := `SELECT id, account_number, owner_name, type, status, balance_cents, currency, created_at, updated_at FROM accounts WHERE id = $1`

	account := &domain.Account{}
	err := p.db.QueryRow(sql, accId).Scan(&account.ID, &account.AccountNumber, &account.OwnerName, &account.Type, &account.Status, &account.BalanceCents, &account.Currency, &account.CreatedAt, &account.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}	

	return account, nil
}
func (p *PostgresStorage) ListAccounts() ([]*domain.Account, error) {
	sql := `SELECT id, account_number, owner_name, type, status, balance_cents, currency, created_at, updated_at FROM accounts`

	rows, err := p.db.Query(sql)

	if err != nil {
		return nil, fmt.Errorf("failed to list accounts: %w", err)
	}
	
	defer rows.Close()

	accounts := []*domain.Account{}
	for rows.Next() {
		account := &domain.Account{}
		err := rows.Scan(&account.ID, &account.AccountNumber, &account.OwnerName, &account.Type, &account.Status, &account.BalanceCents, &account.Currency, &account.CreatedAt, &account.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan account: %w", err)
		}
		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating account rows: %w", err)
	}

	return accounts, nil
}
func (p *PostgresStorage) Deposit(accId string, amountCents int64) error {

	account, err := p.GetAccount(accId)
	if err != nil {
		return fmt.Errorf("failed to get account: %w", err)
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

	p.CreateTransaction(&transaction)

	return nil
}
func (p *PostgresStorage) Withdraw(accId string, amountCents int64) error {
	
	account, err := p.GetAccount(accId)
	if err != nil {
		return fmt.Errorf("failed to get account: %w", err)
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

	p.CreateTransaction(&transaction)

	return nil
}
func (p *PostgresStorage) Transfer(fromId string, toId string, amountCents int64) error {
	

	fromAccount, err := p.GetAccount(fromId)
	if err != nil {
		return fmt.Errorf("failed to get account: %w", err)
	}

	toAccount, err := p.GetAccount(toId)
	if err != nil {
		return fmt.Errorf("failed to get account: %w", err)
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

	p.CreateTransaction(&transactionFrom)
	p.CreateTransaction(&transactionTo)

	return nil
}

func (p *PostgresStorage) CreateTransaction(transaction *domain.Transaction) error {
	sql := `
	INSERT INTO transactions (id, account_id, type, amount_cents, balance_after_cents, counterparty_id, reference, created_at) 
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := p.db.Exec(sql, transaction.ID, transaction.AccountID, transaction.Type, transaction.AmountCents, transaction.BalanceAfterCents, transaction.CounterpartyID, transaction.Reference, transaction.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}
	return nil
}

func (p *PostgresStorage) GetTransactions(accId string) ([]*domain.Transaction, error) {

	sql := `SELECT id, account_id, type, amount_cents, balance_after_cents, counterparty_id, reference, created_at FROM transactions WHERE account_id = $1 ORDER BY created_at DESC`

	rows, err := p.db.Query(sql, accId)

	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}

	defer rows.Close()

	transactions := []*domain.Transaction{}

	for rows.Next() {
		transaction := &domain.Transaction{}
		err := rows.Scan(&transaction.ID, &transaction.AccountID, &transaction.Type, &transaction.AmountCents, &transaction.BalanceAfterCents, &transaction.CounterpartyID, &transaction.Reference, &transaction.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, transaction)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating transaction rows: %w", err)
	}

	return transactions, nil
}

func (p *PostgresStorage) DeleteAccount(accId string) error {

	return nil
}