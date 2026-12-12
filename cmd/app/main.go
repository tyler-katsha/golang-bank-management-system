package main

import (
	"fmt"
	"github.com/tyler-katsha/golang-bank-management-system/internal/repository"
	"github.com/tyler-katsha/golang-bank-management-system/internal/service"
	"github.com/tyler-katsha/golang-bank-management-system/ui"
)

func main() {
	fmt.Println("Initializing Bank Management System...")
	connStr := "postgres://postgres:your_password@localhost:5432/golangBank?sslmode=disable"
	
	repo, err := repository.NewPostgresStorage(connStr)

	if err != nil {
		fmt.Printf("Failed to initialize repository: %v\n", err)
		return
	}
	
	defer repo.Close()

	svc := service.NewBankService(repo)
	appUI := ui.NewBankUI(svc)

	fmt.Println("Starting Bank Management System...")
	appUI.Run()

	fmt.Println("Application exited.")
}
