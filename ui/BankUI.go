package ui

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/tyler-katsha/golang-bank-management-system/internal/domain"
	"github.com/tyler-katsha/golang-bank-management-system/internal/service"
)

const (
	tabCreate = iota
	tabDeposit
)

type BankUI struct {
	svc      *service.BankService
	win      *app.Window
	th       *material.Theme
	accounts []*domain.Account

	// Navigation tabs
	activeTab     int
	tabCreateBtn  widget.Clickable
	tabDepositBtn widget.Clickable

	// Create Account form state
	ownerEditor    widget.Editor
	currencyEditor widget.Editor
	accTypeEnum    widget.Enum
	createBtn      widget.Clickable

	// Deposit form state
	accIDEditor  widget.Editor
	amountEditor widget.Editor
	depositBtn   widget.Clickable

	// Account list state
	list widget.List

	// Inline status feedback
	statusMsg   string
	statusIsErr bool
}

func NewBankUI(svc *service.BankService) *BankUI {
	u := &BankUI{
		svc:       svc,
		win:       new(app.Window),
		th:        material.NewTheme(),
		activeTab: tabCreate,
	}

	u.ownerEditor.SingleLine = true
	u.currencyEditor.SingleLine = true
	u.currencyEditor.SetText("ZAR")
	u.accTypeEnum.Value = "SAVINGS"

	u.accIDEditor.SingleLine = true
	u.amountEditor.SingleLine = true
	u.list.Axis = layout.Vertical

	return u
}

func (u *BankUI) Run() {
	u.refreshAccounts()

	go func() {
		u.win.Option(
			app.Title("Bank Management System"),
			app.Size(unit.Dp(900), unit.Dp(540)),
		)
		if err := u.loop(); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()

	app.Main()
}

func (u *BankUI) loop() error {
	var ops op.Ops

	for {
		switch e := u.win.Event().(type) {
		case app.DestroyEvent:
			return e.Err

		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)

			// Handle tab switches
			if u.tabCreateBtn.Clicked(gtx) {
				u.activeTab = tabCreate
				u.statusMsg = ""
			}
			if u.tabDepositBtn.Clicked(gtx) {
				u.activeTab = tabDeposit
				u.statusMsg = ""
			}

			// Handle form submissions
			if u.createBtn.Clicked(gtx) {
				u.handleCreateAccount()
			}
			if u.depositBtn.Clicked(gtx) {
				u.handleDeposit()
			}

			// Split layout: 40% action panel on the left, 60% account list on the right
			layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(0.40, u.layoutLeftPanel),
				layout.Flexed(0.60, u.layoutAccountList),
			)

			e.Frame(gtx.Ops)
		}
	}
}

func (u *BankUI) layoutLeftPanel(gtx layout.Context) layout.Dimensions {
	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(u.layoutTabs),
			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if u.activeTab == tabCreate {
					return u.layoutCreateAccountForm(gtx)
				}
				return u.layoutDepositForm(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
			layout.Rigid(u.layoutStatus),
		)
	})
}

func (u *BankUI) layoutTabs(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return u.tabButton(gtx, &u.tabCreateBtn, "Create Account", u.activeTab == tabCreate)
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return u.tabButton(gtx, &u.tabDepositBtn, "Deposit", u.activeTab == tabDeposit)
		}),
	)
}

func (u *BankUI) tabButton(gtx layout.Context, clickable *widget.Clickable, label string, active bool) layout.Dimensions {
	btn := material.Button(u.th, clickable, label)
	if !active {
		btn.Background = color.NRGBA{R: 225, G: 225, B: 225, A: 255}
		btn.Color = color.NRGBA{R: 50, G: 50, B: 50, A: 255}
	}
	return btn.Layout(gtx)
}

func (u *BankUI) layoutCreateAccountForm(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return material.H6(u.th, "New Bank Account").Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.ownerEditor, "Owner Full Name")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.currencyEditor, "Currency (e.g. ZAR, USD)")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return material.Body2(u.th, "Account Type").Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Rigid(material.RadioButton(u.th, &u.accTypeEnum, "SAVINGS", "Savings").Layout),
				layout.Rigid(layout.Spacer{Width: unit.Dp(16)}.Layout),
				layout.Rigid(material.RadioButton(u.th, &u.accTypeEnum, "CHECKING", "Checking").Layout),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return material.Button(u.th, &u.createBtn, "Create Account").Layout(gtx)
		}),
	)
}

func (u *BankUI) layoutDepositForm(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return material.H6(u.th, "Quick Deposit").Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.accIDEditor, "Account ID")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.amountEditor, "Amount (e.g. 250.00)")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return material.Button(u.th, &u.depositBtn, "Deposit").Layout(gtx)
		}),
	)
}

func (u *BankUI) layoutStatus(gtx layout.Context) layout.Dimensions {
	if u.statusMsg == "" {
		return layout.Dimensions{}
	}
	lbl := material.Body2(u.th, u.statusMsg)
	if u.statusIsErr {
		lbl.Color = color.NRGBA{R: 200, G: 40, B: 40, A: 255}
	} else {
		lbl.Color = color.NRGBA{R: 30, G: 130, B: 60, A: 255}
	}
	return lbl.Layout(gtx)
}

func (u *BankUI) borderedInput(gtx layout.Context, ed *widget.Editor, hint string) layout.Dimensions {
	border := widget.Border{
		Color:        color.NRGBA{R: 180, G: 180, B: 180, A: 255},
		CornerRadius: unit.Dp(4),
		Width:        unit.Dp(1),
	}
	return border.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(8)).Layout(gtx, material.Editor(u.th, ed, hint).Layout)
	})
}

func (u *BankUI) layoutAccountList(gtx layout.Context) layout.Dimensions {
	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				header := fmt.Sprintf("Accounts (%d)", len(u.accounts))
				return material.H6(u.th, header).Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if len(u.accounts) == 0 {
					return material.Body1(u.th, "No accounts yet. Use the form on the left to create one.").Layout(gtx)
				}

				return material.List(u.th, &u.list).Layout(gtx, len(u.accounts), func(gtx layout.Context, i int) layout.Dimensions {
					acc := u.accounts[i]
					rowText := fmt.Sprintf(
						"%s | %s | %s %.2f",
						acc.AccountNumber,
						acc.OwnerName,
						acc.Currency,
						float64(acc.BalanceCents)/100,
					)
					card := widget.Border{
						Color:        color.NRGBA{R: 220, G: 220, B: 220, A: 255},
						CornerRadius: unit.Dp(4),
						Width:        unit.Dp(1),
					}
					return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return card.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.UniformInset(unit.Dp(10)).Layout(gtx, material.Body1(u.th, rowText).Layout)
						})
					})
				})
			}),
		)
	})
}

func (u *BankUI) handleCreateAccount() {
	owner := strings.TrimSpace(u.ownerEditor.Text())
	currency := strings.ToUpper(strings.TrimSpace(u.currencyEditor.Text()))
	var accType domain.AccountType

	switch u.accTypeEnum.Value {
	case "SAVINGS":
		accType = domain.AccountTypeSaving
	case "CHECKING":
		accType = domain.AccountTypeChecking
	default:
		u.statusMsg = "Invalid account type selected."
		u.statusIsErr = true
		return
	}

	if owner == "" {
		u.statusMsg = "Owner name is required."
		u.statusIsErr = true
		return
	}
	if len(currency) != 3 {
		u.statusMsg = "Enter a 3-letter currency code (e.g. ZAR)."
		u.statusIsErr = true
		return
	}

	// Adjust this call to match your exact BankService.CreateAccount signature
	acc, err := u.svc.CreateAccount(owner, accType, currency)
	if err != nil {
		u.statusMsg = err.Error()
		u.statusIsErr = true
		return
	}

	u.ownerEditor.SetText("")
	if u.refreshAccounts() {
		u.statusMsg = fmt.Sprintf("Account %s created.", acc.AccountNumber)
		u.statusIsErr = false
	}
}

func (u *BankUI) handleDeposit() {
	accID := strings.TrimSpace(u.accIDEditor.Text())
	amount, err := strconv.ParseFloat(strings.TrimSpace(u.amountEditor.Text()), 64)
	if err != nil || amount <= 0 {
		u.statusMsg = "Enter a valid positive number."
		u.statusIsErr = true
		return
	}

	amountCents := int64(math.Round(amount * 100))
	if err := u.svc.Deposit(accID, amountCents); err != nil {
		u.statusMsg = err.Error()
		u.statusIsErr = true
		return
	}

	u.amountEditor.SetText("")
	if u.refreshAccounts() {
		u.statusMsg = "Deposit completed."
		u.statusIsErr = false
	}
}

func (u *BankUI) refreshAccounts() bool {
	accs, err := u.svc.ListAccounts()
	if err != nil {
		u.statusMsg = err.Error()
		u.statusIsErr = true
		return false
	}
	u.accounts = accs
	return true
}