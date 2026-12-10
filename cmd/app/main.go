package main

import (
	"github.com/tyler-katsha/bank-management-system-go/internal/repository"
	"github.com/tyler-katsha/bank-management-system-go/internal/service"
	"github.com/tyler-katsha/bank-management-system-go/ui"
)

func main() {
	repo := repository.NewMemoryStorage()
	svc := service.NewBankService(repo)
	appUI := ui.NewBankUI(svc)

	appUI.Run()
}