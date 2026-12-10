package domain

import "time"


type AccountStatus string
type AccountType struct{
	slug string
}

const (
	AccountStatusActive AccountStatus = "ACTIVE"
	AccountStatusFrozen AccountStatus = "FROZEN"
	AccountStatusClosed AccountStatus = "CLOSED"
)

var (
	AccountTypeChecking = AccountType{slug: "CHECKING"}
	AccountTypeSaving = AccountType{slug: "SAVING"}
)

type Account struct {
	ID            string
	AccountNumber string
	OwnerName     string
	Type          AccountType
	Status        AccountStatus
	BalanceCents  int64
	Currency      string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (s AccountType) IsValid() bool {
	switch s {
	case AccountTypeChecking, AccountTypeSaving: return true
	}
	return false
}