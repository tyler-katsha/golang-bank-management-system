package domain

import (
	"database/sql/driver"
	"fmt"
	"time"
)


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

func (a AccountType) String() string {
	return a.slug
}

// Value implements driver.Valuer — called automatically when writing to Postgres
func (a AccountType) Value() (driver.Value, error) {
	if a.slug == "" {
		return nil, fmt.Errorf("account type cannot be empty")
	}
	return a.slug, nil
}

// Scan implements sql.Scanner — called automatically when reading from Postgres
func (a *AccountType) Scan(src any) error {
	if src == nil {
		return fmt.Errorf("cannot scan nil into AccountType")
	}

	var s string
	switch v := src.(type) {
	case string:
		s = v
	case []byte:
		s = string(v)
	default:
		return fmt.Errorf("unsupported type %T for AccountType", src)
	}

	switch s {
	case AccountTypeSaving.slug:
		*a = AccountTypeSaving
	case AccountTypeChecking.slug:
		*a = AccountTypeChecking
	default:
		return fmt.Errorf("invalid AccountType from db: %q", s)
	}
	return nil
}