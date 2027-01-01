package transfers

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
	"app/services"
)

type NewTransfer struct {
	FromAccountID int64  `json:"from_account_id"`
	ToAccountID   int64  `json:"to_account_id"`
	Amount        int64  `json:"amount"`
	Date          string `json:"date"`
	Memo          string `json:"memo"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[NewTransfer]()
	if err != nil {
		return web.Fail(err)
	}
	bid := pages.BudgetID(r)
	if err := ledger.Transfer(r, bid, form.FromAccountID, form.ToAccountID, form.Amount, form.Date, form.Memo); err != nil {
		return pages.Invalid("to_account_id", err)
	}
	services.Capture(r, "transfer_created", map[string]any{"from_account_id": form.FromAccountID, "to_account_id": form.ToAccountID, "source": "web"})
	from, err := ledger.GetAccount(r, bid, form.FromAccountID)
	if err != nil {
		return web.Fail(err)
	}
	pages.Toast(r, "Transferred %s", pages.Money(form.Amount, from.Currency))
	return web.Back()
}
