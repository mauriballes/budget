package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/internal/ledger"
	"app/services"
)

func ListAccounts(r *web.Request) *web.Response {
	accts, err := ledger.ListAccounts(r, budgetID(r))
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, accts)
}

func CreateAccount(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		Name            string `json:"name"`
		Type            string `json:"type"`
		Currency        string `json:"currency"`
		StartingBalance int64  `json:"starting_balance"`
		Date            string `json:"date"`
	}](r)
	if bad != nil {
		return bad
	}
	a, err := ledger.CreateAccount(r, budgetID(r), body.Name, body.Type, body.Currency, body.StartingBalance, body.Date)
	if err != nil {
		return Fail(err)
	}
	services.Capture(r, "account_created", map[string]any{"account_id": a.ID, "account_type": a.Type, "currency": a.Currency, "source": "api"})
	return JSON(http.StatusCreated, a)
}

func UpdateAccount(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		Closed *bool `json:"closed"`
	}](r)
	if bad != nil {
		return bad
	}
	if body.Closed == nil {
		return Fail(fmt.Errorf("closed is required"))
	}
	a, err := ledger.SetAccountClosed(r, budgetID(r), pathID(r), *body.Closed)
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, a)
}

func ListTransactions(r *web.Request) *web.Response {
	txns, err := ledger.ListTransactions(r, budgetID(r), pathID(r))
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, txns)
}

func Reconcile(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		Balance int64  `json:"balance"`
		Date    string `json:"date"`
	}](r)
	if bad != nil {
		return bad
	}
	if err := ledger.Reconcile(r, budgetID(r), pathID(r), body.Balance, body.Date); err != nil {
		return Fail(err)
	}
	a, err := ledger.GetAccount(r, budgetID(r), pathID(r))
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, a)
}

type transactionFields struct {
	AccountID  int64  `json:"account_id"`
	CategoryID *int64 `json:"category_id"`
	Amount     int64  `json:"amount"`
	Date       string `json:"date"`
	Payee      string `json:"payee"`
	Memo       string `json:"memo"`
}

func (f transactionFields) transaction(id int64) ledger.Transaction {
	return ledger.Transaction{
		ID:         id,
		AccountID:  f.AccountID,
		CategoryID: f.CategoryID,
		Amount:     f.Amount,
		Date:       f.Date,
		Payee:      f.Payee,
		Memo:       f.Memo,
	}
}

func CreateTransaction(r *web.Request) *web.Response {
	body, bad := Bind[transactionFields](r)
	if bad != nil {
		return bad
	}
	t, err := ledger.AddTransaction(r, budgetID(r), body.transaction(0))
	if err != nil {
		return Fail(err)
	}
	services.Capture(r, "transaction_created", map[string]any{"account_id": body.AccountID, "categorized": body.CategoryID != nil, "is_outflow": body.Amount < 0, "source": "api"})
	return JSON(http.StatusCreated, t)
}

func UpdateTransaction(r *web.Request) *web.Response {
	sent, bad := Bind[json.RawMessage](r)
	if bad != nil {
		return bad
	}
	bid, id := budgetID(r), pathID(r)
	t, err := db.TransactionValue(r, func(ctx context.Context) (*ledger.Transaction, error) {
		current, err := ledger.GetTransaction(ctx, bid, id)
		if err != nil {
			return nil, err
		}
		fields := transactionFields{current.AccountID, current.CategoryID, current.Amount, current.Date, current.Payee, current.Memo}
		if err := json.Unmarshal(sent, &fields); err != nil {
			return nil, err
		}
		return ledger.UpdateTransaction(ctx, bid, fields.transaction(id))
	})
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, t)
}

func DeleteTransaction(r *web.Request) *web.Response {
	if err := ledger.DeleteTransaction(r, budgetID(r), pathID(r)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

func CreateTransfer(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		FromAccountID int64  `json:"from_account_id"`
		ToAccountID   int64  `json:"to_account_id"`
		Amount        int64  `json:"amount"`
		Date          string `json:"date"`
		Memo          string `json:"memo"`
	}](r)
	if bad != nil {
		return bad
	}
	if err := ledger.Transfer(r, budgetID(r), body.FromAccountID, body.ToAccountID, body.Amount, body.Date, body.Memo); err != nil {
		return Fail(err)
	}
	services.Capture(r, "transfer_created", map[string]any{"from_account_id": body.FromAccountID, "to_account_id": body.ToAccountID, "source": "api"})
	return JSON(http.StatusCreated, map[string]string{"ok": "true"})
}
