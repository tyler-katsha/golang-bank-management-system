package service

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"
	"uuid"

	"github.com/tyler-katsha/golang-bank-management-system/internal/domain"
	"github.com/tyler-katsha/golang-bank-management-system/internal/repository"
)

type BankService struct {
	repo repository.BankRepository
}

func NewBankService(repo repository.BankRepository) *BankService {
	return &BankService{
		repo: repo,
	}
}

func (s *BankService) CreateAccount(ownerName string, accType domain.AccountType, currency string) (*domain.Account,error) {

	ownerName = strings.TrimSpace(ownerName)

	if ownerName == "" {
		return nil,domain.ErrOwnerNameRequired
	}

	if !accType.IsValid() {
		return nil, fmt.Errorf("Invalid account type: %s", accType)
	}

	currency = strings.ToUpper(strings.TrimSpace(currency))

	if currency == "" {
		currency = "USD"
	}

	now := time.Now()

	account := domain.Account{
		ID: uuid.New().String(),
		AccountNumber: generateAccountNumber(),
		OwnerName: ownerName,
		Type: accType,
		Status: domain.AccountStatusActive,
		BalanceCents: 0,
		Currency: currency,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.CreateAccount(&account); err != nil {
		return nil,err
	}

	return &account,nil
}

func (s *BankService) GetAccount(accId string) (*domain.Account,error) {
	if strings.TrimSpace(accId) == "" {
		return nil, domain.ErrAccountDoesntExist
	}
	return s.repo.GetAccount(accId)
}

func (s *BankService) ListAccounts() ([]*domain.Account, error) {
	return s.repo.ListAccounts()
}

func (s *BankService) Deposit(accId string, amountCents int64) error {
	if amountCents <= 0 {
		return domain.ErrInvalidAmount
	}
	return s.repo.Deposit(accId,amountCents)
}

func (s *BankService) Withdraw(accId string, amountCents int64) error {
	if amountCents <= 0 {
		return domain.ErrInvalidAmount
	}
	return s.repo.Withdraw(accId,amountCents)
}

func (s *BankService) Transfer(fromId string, toId string, amountCents int64) error {
	if amountCents <= 0 {
		return domain.ErrInvalidAmount
	}
	if fromId == toId {
		return domain.ErrSameAccount
	}
	return s.repo.Transfer(fromId,toId,amountCents)
}

func (s *BankService) GetTransactions(accId string) ([]*domain.Transaction,error) {
	if strings.TrimSpace(accId) == "" {
		return nil, domain.ErrAccountDoesntExist
	}

	return s.repo.GetTransactions(accId)
}

func (s *BankService) DeleteAccount(accId string) error {
	if strings.TrimSpace(accId) == "" {
		return domain.ErrAccountDoesntExist
	}
	return s.repo.DeleteAccount(accId)
}

func generateAccountNumber() string {
	n, err := rand.Int(rand.Reader,big.NewInt(900_000_000_0))
	if err != nil {
		return fmt.Sprintf("%010d",time.Now().UnixNano() % 10_000_000_000)
	}
	return fmt.Sprintf("%d",n.Int64() + 10_000_000_000)
}