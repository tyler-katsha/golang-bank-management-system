package main

import (
	"fmt"
	"github.com/tyler-katsha/golang-bank-management-system/internal/repository"
	"github.com/tyler-katsha/golang-bank-management-system/internal/service"
	"github.com/tyler-katsha/golang-bank-management-system/ui"
)

func main() {
	fmt.Println("Initializing Bank Management System...")
	repo := repository.NewMemoryStorage()
	svc := service.NewBankService(repo)
	appUI := ui.NewBankUI(svc)

	fmt.Println("Starting Bank Management System...")
	appUI.Run()

	fmt.Println("Application exited.")
}
