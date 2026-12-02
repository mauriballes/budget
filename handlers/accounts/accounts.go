package accounts

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
)

type NewAccount struct {
	Name            string `json:"name"`
	Type            string `json:"type"`
	Currency        string `json:"currency"`
	StartingBalance int64  `json:"starting_balance"`
	Date            string `json:"date"`
}

type AccountState struct {
	Closed bool `json:"closed"`
}

func Index(r *web.Request) *web.Response {
	return inertia.Render("Accounts/Index")
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	uid := pages.UserID(r)
	account, err := ledger.GetAccount(r, uid, id)
	if errors.Is(err, ledger.ErrNotFound) {
		return pages.NotFound("Account not found.")
	}
	if err != nil {
		return web.Fail(err)
	}
	transactions, err := pages.OrEmpty(ledger.ListTransactions(r, uid, id))
	if err != nil {
		return web.Fail(err)
	}
	categories, err := pages.OrEmpty(ledger.ListCategories(r, uid))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Accounts/Show", inertia.Props{"account": account, "transactions": transactions, "categories": categories})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[NewAccount]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := ledger.CreateAccount(r, pages.UserID(r), form.Name, form.Type, form.Currency, form.StartingBalance, form.Date); err != nil {
		return pages.Invalid("name", err)
	}
	pages.Toast(r, "Added %s", form.Name)
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[AccountState]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := ledger.SetAccountClosed(r, pages.UserID(r), id, form.Closed); err != nil {
		return pages.Invalid("closed", err)
	}
	if form.Closed {
		pages.Toast(r, "Account closed")
	} else {
		pages.Toast(r, "Account reopened")
	}
	return web.Back()
}
