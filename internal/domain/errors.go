package domain

import "errors"

var (
	ErrAccountDoesntExist = errors.New("Account doesn't exist")
	ErrAccountAlreadyExist = errors.New("Account already exists")
	ErrTransactionAlreadyExist = errors.New("Transaction already exists")
	ErrInsuffientFunds = errors.New("Insuffient Funds")
	ErrInvalidAmount = errors.New("You can't transfer negative amounts")
	ErrSameAccount = errors.New("It's not possible to transfer to yourself")
	ErrOwnerNameRequired = errors.New("Owner name required")
)