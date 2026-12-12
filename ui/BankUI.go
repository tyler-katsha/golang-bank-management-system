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
	tabWithdraw
	tabTransfer
	tabDelete
)

type BankUI struct {
	svc      *service.BankService
	win      *app.Window
	th       *material.Theme
	accounts []*domain.Account

	// Navigation tabs
	activeTab      int
	tabCreateBtn   widget.Clickable
	tabDepositBtn  widget.Clickable
	tabWithdrawBtn widget.Clickable
	tabTransferBtn widget.Clickable
	tabDeleteBtn   widget.Clickable

	// Create Account form
	ownerEditor    widget.Editor
	currencyEditor widget.Editor
	accTypeEnum    widget.Enum
	createBtn      widget.Clickable

	// Deposit form
	depositAccIDEditor  widget.Editor
	depositAmountEditor widget.Editor
	depositBtn          widget.Clickable

	// Withdraw form
	withdrawAccIDEditor  widget.Editor
	withdrawAmountEditor widget.Editor
	withdrawBtn          widget.Clickable

	// Transfer form
	transferFromEditor   widget.Editor
	transferToEditor     widget.Editor
	transferAmountEditor widget.Editor
	transferBtn          widget.Clickable

	// Delete Account form
	deleteAccIDEditor widget.Editor
	deleteConfirm     widget.Bool
	deleteBtn         widget.Clickable

	// Account list state
	list       widget.List
	accClicks  []widget.Clickable
	selectedID string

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

	// Configure single-line inputs
	singleLineEditors := []*widget.Editor{
		&u.ownerEditor,
		&u.currencyEditor,
		&u.depositAccIDEditor,
		&u.depositAmountEditor,
		&u.withdrawAccIDEditor,
		&u.withdrawAmountEditor,
		&u.transferFromEditor,
		&u.transferToEditor,
		&u.transferAmountEditor,
		&u.deleteAccIDEditor,
	}
	for _, ed := range singleLineEditors {
		ed.SingleLine = true
	}

	u.currencyEditor.SetText("ZAR")
	u.accTypeEnum.Value = "SAVINGS"
	u.list.Axis = layout.Vertical

	return u
}

func (u *BankUI) Run() {
	u.refreshAccounts()

	go func() {
		u.win.Option(
			app.Title("Bank Management System"),
			app.Size(unit.Dp(980), unit.Dp(580)),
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
				u.switchTab(tabCreate)
			}
			if u.tabDepositBtn.Clicked(gtx) {
				u.switchTab(tabDeposit)
			}
			if u.tabWithdrawBtn.Clicked(gtx) {
				u.switchTab(tabWithdraw)
			}
			if u.tabTransferBtn.Clicked(gtx) {
				u.switchTab(tabTransfer)
			}
			if u.tabDeleteBtn.Clicked(gtx) {
				u.switchTab(tabDelete)
			}

			// Handle form submissions
			if u.createBtn.Clicked(gtx) {
				u.handleCreateAccount()
			}
			if u.depositBtn.Clicked(gtx) {
				u.handleDeposit()
			}
			if u.withdrawBtn.Clicked(gtx) {
				u.handleWithdraw()
			}
			if u.transferBtn.Clicked(gtx) {
				u.handleTransfer()
			}
			if u.deleteBtn.Clicked(gtx) {
				u.handleDeleteAccount()
			}

			// Split layout: 42% action panel on the left, 58% account list on the right
			layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(0.42, u.layoutLeftPanel),
				layout.Flexed(0.58, u.layoutAccountList),
			)

			e.Frame(gtx.Ops)
		}
	}
}

func (u *BankUI) switchTab(tab int) {
	u.activeTab = tab
	u.statusMsg = ""
	u.deleteConfirm.Value = false
}

func (u *BankUI) setStatus(msg string, isErr bool) {
	u.statusMsg = msg
	u.statusIsErr = isErr
}

func (u *BankUI) selectAccount(accID string) {
	u.selectedID = accID

	switch u.activeTab {
	case tabCreate:
		u.activeTab = tabDeposit
		u.depositAccIDEditor.SetText(accID)
	case tabDeposit:
		u.depositAccIDEditor.SetText(accID)
	case tabWithdraw:
		u.withdrawAccIDEditor.SetText(accID)
	case tabTransfer:
		from := strings.TrimSpace(u.transferFromEditor.Text())
		to := strings.TrimSpace(u.transferToEditor.Text())
		if from == "" {
			u.transferFromEditor.SetText(accID)
		} else if to == "" && from != accID {
			u.transferToEditor.SetText(accID)
		} else {
			u.transferFromEditor.SetText(accID)
			u.transferToEditor.SetText("")
		}
	case tabDelete:
		u.deleteAccIDEditor.SetText(accID)
		u.deleteConfirm.Value = false
	}

	// Redraw immediately so the left panel reflects the filled ID
	u.win.Invalidate()
}

func (u *BankUI) layoutLeftPanel(gtx layout.Context) layout.Dimensions {
	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(u.layoutTabs),
			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				switch u.activeTab {
				case tabCreate:
					return u.layoutCreateAccountForm(gtx)
				case tabDeposit:
					return u.layoutDepositForm(gtx)
				case tabWithdraw:
					return u.layoutWithdrawForm(gtx)
				case tabTransfer:
					return u.layoutTransferForm(gtx)
				case tabDelete:
					return u.layoutDeleteForm(gtx)
				default:
					return layout.Dimensions{}
				}
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
			layout.Rigid(u.layoutStatus),
		)
	})
}

func (u *BankUI) layoutTabs(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return u.tabButton(gtx, &u.tabCreateBtn, "Create", u.activeTab == tabCreate, false)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return u.tabButton(gtx, &u.tabDepositBtn, "Deposit", u.activeTab == tabDeposit, false)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return u.tabButton(gtx, &u.tabWithdrawBtn, "Withdraw", u.activeTab == tabWithdraw, false)
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return u.tabButton(gtx, &u.tabTransferBtn, "Transfer", u.activeTab == tabTransfer, false)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return u.tabButton(gtx, &u.tabDeleteBtn, "Delete", u.activeTab == tabDelete, true)
				}),
			)
		}),
	)
}

func (u *BankUI) tabButton(gtx layout.Context, clickable *widget.Clickable, label string, active bool, danger bool) layout.Dimensions {
	btn := material.Button(u.th, clickable, label)
	if active && danger {
		btn.Background = color.NRGBA{R: 195, G: 45, B: 45, A: 255}
	} else if !active {
		btn.Background = color.NRGBA{R: 225, G: 225, B: 225, A: 255}
		btn.Color = color.NRGBA{R: 50, G: 50, B: 50, A: 255}
	}
	return btn.Layout(gtx)
}

func (u *BankUI) layoutCreateAccountForm(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(material.H6(u.th, "New Bank Account").Layout),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.ownerEditor, "Owner Full Name")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.currencyEditor, "Currency (e.g. ZAR, USD)")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(material.Body2(u.th, "Account Type").Layout),
		layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Rigid(material.RadioButton(u.th, &u.accTypeEnum, "SAVINGS", "Savings").Layout),
				layout.Rigid(layout.Spacer{Width: unit.Dp(16)}.Layout),
				layout.Rigid(material.RadioButton(u.th, &u.accTypeEnum, "CHECKING", "Checking").Layout),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
		layout.Rigid(material.Button(u.th, &u.createBtn, "Create Account").Layout),
	)
}

func (u *BankUI) layoutDepositForm(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(material.H6(u.th, "Deposit Funds").Layout),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.depositAccIDEditor, "Account ID (or click an account)")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.depositAmountEditor, "Amount (e.g. 250.00)")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
		layout.Rigid(material.Button(u.th, &u.depositBtn, "Deposit").Layout),
	)
}

func (u *BankUI) layoutWithdrawForm(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(material.H6(u.th, "Withdraw Funds").Layout),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.withdrawAccIDEditor, "Account ID (or click an account)")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.withdrawAmountEditor, "Amount (e.g. 100.00)")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
		layout.Rigid(material.Button(u.th, &u.withdrawBtn, "Withdraw").Layout),
	)
}

func (u *BankUI) layoutTransferForm(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(material.H6(u.th, "Transfer Between Accounts").Layout),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.transferFromEditor, "From Account ID")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.transferToEditor, "To Account ID")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.transferAmountEditor, "Amount (e.g. 150.00)")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
		layout.Rigid(material.Button(u.th, &u.transferBtn, "Transfer").Layout),
	)
}

func (u *BankUI) layoutDeleteForm(gtx layout.Context) layout.Dimensions {
	delBtn := material.Button(u.th, &u.deleteBtn, "Delete Account")
	delBtn.Background = color.NRGBA{R: 195, G: 45, B: 45, A: 255}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(material.H6(u.th, "Delete Account").Layout),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.borderedInput(gtx, &u.deleteAccIDEditor, "Account ID to delete")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(material.CheckBox(u.th, &u.deleteConfirm, "Confirm permanent deletion").Layout),
		layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
		layout.Rigid(delBtn.Layout),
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
	if len(u.accClicks) < len(u.accounts) {
		u.accClicks = make([]widget.Clickable, len(u.accounts))
	}

	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				header := fmt.Sprintf("Accounts (%d)", len(u.accounts))
				return material.H6(u.th, header).Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				hint := material.Caption(u.th, "Click an account to fill its ID into the active form.")
				hint.Color = color.NRGBA{R: 110, G: 110, B: 110, A: 255}
				return hint.Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if len(u.accounts) == 0 {
					return material.Body1(u.th, "No accounts yet. Use the Create tab to add one.").Layout(gtx)
				}

				return material.List(u.th, &u.list).Layout(gtx, len(u.accounts), func(gtx layout.Context, i int) layout.Dimensions {
					acc := u.accounts[i]
					if u.accClicks[i].Clicked(gtx) {
						u.selectAccount(acc.ID)
					}

					borderColor := color.NRGBA{R: 220, G: 220, B: 220, A: 255}
					borderWidth := unit.Dp(1)
					if acc.ID == u.selectedID {
						borderColor = u.th.Palette.ContrastBg
						borderWidth = unit.Dp(2)
					}

					card := widget.Border{
						Color:        borderColor,
						CornerRadius: unit.Dp(4),
						Width:        borderWidth,
					}

					primaryLine := fmt.Sprintf("%s  —  %s %.2f", acc.OwnerName, acc.Currency, float64(acc.BalanceCents)/100)
					metaLine := fmt.Sprintf("ID: %s  |  No: %s", acc.ID, acc.AccountNumber)

					return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return card.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return material.Clickable(gtx, &u.accClicks[i], func(gtx layout.Context) layout.Dimensions {
								return layout.UniformInset(unit.Dp(10)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(material.Body1(u.th, primaryLine).Layout),
										layout.Rigid(layout.Spacer{Height: unit.Dp(2)}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											lbl := material.Caption(u.th, metaLine)
											lbl.Color = color.NRGBA{R: 100, G: 100, B: 100, A: 255}
											return lbl.Layout(gtx)
										}),
									)
								})
							})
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
		u.setStatus("Invalid account type selected.", true)
		return
	}

	if owner == "" {
		u.setStatus("Owner name is required.", true)
		return
	}
	if len(currency) != 3 {
		u.setStatus("Enter a 3-letter currency code (e.g. ZAR).", true)
		return
	}

	acc, err := u.svc.CreateAccount(owner, accType, currency)
	if err != nil {
		u.setStatus(err.Error(), true)
		return
	}

	u.ownerEditor.SetText("")
	if u.refreshAccounts() {
		u.setStatus(fmt.Sprintf("Account %s created (ID: %s).", acc.AccountNumber, acc.ID), false)
	}
}

func (u *BankUI) handleDeposit() {
	accID := strings.TrimSpace(u.depositAccIDEditor.Text())
	if accID == "" {
		u.setStatus("Account ID is required.", true)
		return
	}

	amountCents, err := parseAmountCents(u.depositAmountEditor.Text())
	if err != nil {
		u.setStatus(err.Error(), true)
		return
	}

	if err := u.svc.Deposit(accID, amountCents); err != nil {
		u.setStatus(err.Error(), true)
		return
	}

	u.depositAmountEditor.SetText("")
	if u.refreshAccounts() {
		u.setStatus("Deposit completed.", false)
	}
}

func (u *BankUI) handleWithdraw() {
	accID := strings.TrimSpace(u.withdrawAccIDEditor.Text())
	if accID == "" {
		u.setStatus("Account ID is required.", true)
		return
	}

	amountCents, err := parseAmountCents(u.withdrawAmountEditor.Text())
	if err != nil {
		u.setStatus(err.Error(), true)
		return
	}

	if err := u.svc.Withdraw(accID, amountCents); err != nil {
		u.setStatus(err.Error(), true)
		return
	}

	u.withdrawAmountEditor.SetText("")
	if u.refreshAccounts() {
		u.setStatus("Withdrawal completed.", false)
	}
}

func (u *BankUI) handleTransfer() {
	fromID := strings.TrimSpace(u.transferFromEditor.Text())
	toID := strings.TrimSpace(u.transferToEditor.Text())

	if fromID == "" || toID == "" {
		u.setStatus("Both source and destination Account IDs are required.", true)
		return
	}
	if fromID == toID {
		u.setStatus("Source and destination accounts must be different.", true)
		return
	}

	amountCents, err := parseAmountCents(u.transferAmountEditor.Text())
	if err != nil {
		u.setStatus(err.Error(), true)
		return
	}

	if err := u.svc.Transfer(fromID, toID, amountCents); err != nil {
		u.setStatus(err.Error(), true)
		return
	}

	u.transferAmountEditor.SetText("")
	if u.refreshAccounts() {
		u.setStatus("Transfer completed.", false)
	}
}

func (u *BankUI) handleDeleteAccount() {
	accID := strings.TrimSpace(u.deleteAccIDEditor.Text())
	if accID == "" {
		u.setStatus("Account ID is required.", true)
		return
	}
	if !u.deleteConfirm.Value {
		u.setStatus("Tick the confirmation box before deleting.", true)
		return
	}

	if err := u.svc.DeleteAccount(accID); err != nil {
		u.setStatus(err.Error(), true)
		return
	}

	if u.selectedID == accID {
		u.selectedID = ""
	}
	u.deleteAccIDEditor.SetText("")
	u.deleteConfirm.Value = false
	if u.refreshAccounts() {
		u.setStatus("Account deleted.", false)
	}
}

func (u *BankUI) refreshAccounts() bool {
	accs, err := u.svc.ListAccounts()
	if err != nil {
		u.setStatus(err.Error(), true)
		return false
	}
	u.accounts = accs
	u.accClicks = make([]widget.Clickable, len(accs))
	return true
}

func parseAmountCents(raw string) (int64, error) {
	amount, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
		return 0, fmt.Errorf("enter a valid positive amount")
	}
	cents := int64(math.Round(amount * 100))
	if cents <= 0 {
		return 0, fmt.Errorf("amount must be at least 0.01")
	}
	return cents, nil
}