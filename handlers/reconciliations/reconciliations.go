package reconciliations

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
)

type Reconcile struct {
	Balance int64  `json:"balance"`
	Date    string `json:"date"`
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[Reconcile]()
	if err != nil {
		return web.Fail(err)
	}
	bid := pages.BudgetID(r)
	if err := ledger.Reconcile(r, bid, id, form.Balance, form.Date); err != nil {
		return pages.Invalid("balance", err)
	}
	account, err := ledger.GetAccount(r, bid, id)
	if err != nil {
		return web.Fail(err)
	}
	pages.Toast(r, "Balance set to %s", pages.Money(form.Balance, account.Currency))
	return web.Back()
}
