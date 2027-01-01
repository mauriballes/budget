package confirmations

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
	"app/services"
)

type Confirm struct {
	AccountID  int64  `json:"account_id"`
	CategoryID int64  `json:"category_id"`
	Amount     int64  `json:"amount"`
	Date       string `json:"date"`
}

type Confirmed struct {
	*ledger.ConfirmResult
	Month        string `json:"month"`
	CategoryName string `json:"category_name"`
	AccountName  string `json:"account_name"`
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[Confirm]()
	if err != nil {
		return web.Fail(err)
	}
	bid := pages.BudgetID(r)
	res, err := ledger.ConfirmDraft(r, bid, id, form.AccountID, form.CategoryID, form.Amount, form.Date, "", "", nil)
	if err != nil {
		return pages.Invalid("confirm", err)
	}
	services.Capture(r, "draft_confirmed", map[string]any{"category_id": form.CategoryID, "account_id": form.AccountID, "overspent": res.Overspent, "source": "web"})
	confirmed := Confirmed{ConfirmResult: res, Month: res.Transaction.Date[:7]}
	if c, err := ledger.GetCategory(r, bid, form.CategoryID); err == nil {
		confirmed.CategoryName = c.Name
	}
	if a, err := ledger.GetAccount(r, bid, form.AccountID); err == nil {
		confirmed.AccountName = a.Name
	}
	inertia.Flash(r, "confirmed", confirmed)
	return web.Redirect(fmt.Sprintf("/inbox/%d", id))
}
