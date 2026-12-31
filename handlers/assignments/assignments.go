package assignments

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
)

type Assignment struct {
	CategoryID int64  `json:"category_id"`
	Month      string `json:"month"`
	Amount     int64  `json:"amount"`
	Message    string `json:"message"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[Assignment]()
	if err != nil {
		return web.Fail(err)
	}
	bid := pages.BudgetID(r)
	if err := ledger.Assign(r, bid, form.CategoryID, form.Month, form.Amount); err != nil {
		return pages.Invalid("amount", err)
	}
	c, err := ledger.GetCategory(r, bid, form.CategoryID)
	if err != nil {
		return web.Fail(err)
	}
	switch {
	case form.Message == "cover":
		pages.Toast(r, "Covered %s from Ready to Assign", pages.Money(form.Amount, c.Currency))
	case form.Amount < 0:
		pages.Toast(r, "Moved %s from %s to Ready to Assign", pages.Money(-form.Amount, c.Currency), c.Name)
	default:
		pages.Toast(r, "Saved: %s added to %s", pages.Money(form.Amount, c.Currency), c.Name)
	}
	return web.Back()
}
