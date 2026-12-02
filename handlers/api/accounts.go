package api

import (
	"fmt"
	"net/http"

	"go.laravel.com/web"

	"app/internal/ledger"
)

func ListAccounts(r *web.Request) *web.Response {
	accts, err := ledger.ListAccounts(r, userID(r))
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
	a, err := ledger.CreateAccount(r, userID(r), body.Name, body.Type, body.Currency, body.StartingBalance, body.Date)
	if err != nil {
		return Fail(err)
	}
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
	a, err := ledger.SetAccountClosed(r, userID(r), pathID(r), *body.Closed)
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, a)
}

func ListTransactions(r *web.Request) *web.Response {
	txns, err := ledger.ListTransactions(r, userID(r), pathID(r))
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
	if err := ledger.Reconcile(r, userID(r), pathID(r), body.Balance, body.Date); err != nil {
		return Fail(err)
	}
	a, err := ledger.GetAccount(r, userID(r), pathID(r))
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, a)
}

func CreateTransaction(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		AccountID  int64  `json:"account_id"`
		CategoryID *int64 `json:"category_id"`
		Amount     int64  `json:"amount"`
		Date       string `json:"date"`
		Payee      string `json:"payee"`
		Memo       string `json:"memo"`
	}](r)
	if bad != nil {
		return bad
	}
	t, err := ledger.AddTransaction(r, userID(r), ledger.Transaction{
		AccountID:  body.AccountID,
		CategoryID: body.CategoryID,
		Amount:     body.Amount,
		Date:       body.Date,
		Payee:      body.Payee,
		Memo:       body.Memo,
	})
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusCreated, t)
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
	if err := ledger.Transfer(r, userID(r), body.FromAccountID, body.ToAccountID, body.Amount, body.Date, body.Memo); err != nil {
		return Fail(err)
	}
	return JSON(http.StatusCreated, map[string]string{"ok": "true"})
}
