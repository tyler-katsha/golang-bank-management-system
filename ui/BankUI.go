package ui

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/tyler-katsha/golang-bank-management-system/internal/domain"
	"github.com/tyler-katsha/golang-bank-management-system/internal/service"
)

type BankUI struct {
	svc      *service.BankService
	win      fyne.Window
	accounts []*domain.Account
	list     *widget.List
}

func NewBankUI(svc *service.BankService) *BankUI {
	a := app.New()
	win := a.NewWindow("Bank Management System")
	win.Resize(fyne.NewSize(800, 500))

	return &BankUI{
		svc: svc,
		win: win,
	}
}

func (u *BankUI) Run() {
	u.refreshAccounts()

	// Account List Widget
	u.list = widget.NewList(
		func() int { return len(u.accounts) },
		func() fyne.CanvasObject { return widget.NewLabel("template") },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			acc := u.accounts[id]
			obj.(*widget.Label).SetText(fmt.Sprintf(
				"%s | %s | %s %.2f",
				acc.AccountNumber,
				acc.OwnerName,
				acc.Currency,
				float64(acc.BalanceCents)/100,
			))
		},
	)

	// Deposit Form
	accIDEntry := widget.NewEntry()
	accIDEntry.SetPlaceHolder("Account ID")

	amountEntry := widget.NewEntry()
	amountEntry.SetPlaceHolder("Amount (e.g. 250.00)")

	depositBtn := widget.NewButton("Deposit", func() {
		amount, err := strconv.ParseFloat(amountEntry.Text, 64)
		if err != nil {
			dialog.ShowError(fmt.Errorf("enter a valid number"), u.win)
			return
		}

		// Convert to cents and call the service layer
		amountCents := int64(amount * 100)
		if err := u.svc.Deposit(accIDEntry.Text, amountCents); err != nil {
			dialog.ShowError(err, u.win)
			return
		}

		amountEntry.SetText("")
		u.refreshAccounts()
		u.list.Refresh()
		dialog.ShowInformation("Success", "Deposit completed.", u.win)
	})

	form := container.NewVBox(
		widget.NewLabelWithStyle("Quick Deposit", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		accIDEntry,
		amountEntry,
		depositBtn,
	)

	// Split layout: form on the left, account list on the right
	content := container.NewHSplit(form, u.list)
	content.Offset = 0.35

	u.win.SetContent(content)
	u.win.ShowAndRun()
}

func (u *BankUI) refreshAccounts() {
	accs, err := u.svc.ListAccounts()
	if err != nil {
		dialog.ShowError(err, u.win)
		return
	}
	u.accounts = accs
}
