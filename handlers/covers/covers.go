package covers

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
	"app/services"
)

type Cover struct {
	FromCategoryID int64  `json:"from_category_id"`
	ToCategoryID   int64  `json:"to_category_id"`
	Month          string `json:"month"`
	Amount         int64  `json:"amount"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[Cover]()
	if err != nil {
		return web.Fail(err)
	}
	bid := pages.BudgetID(r)
	if err := ledger.Cover(r, bid, form.FromCategoryID, form.ToCategoryID, form.Month, form.Amount); err != nil {
		return pages.Invalid("from_category_id", err)
	}
	services.Capture(r, "category_covered", map[string]any{"from_category_id": form.FromCategoryID, "to_category_id": form.ToCategoryID, "month": form.Month, "source": "web"})
	from, err := ledger.GetCategory(r, bid, form.FromCategoryID)
	if err != nil {
		return web.Fail(err)
	}
	to, err := ledger.GetCategory(r, bid, form.ToCategoryID)
	if err != nil {
		return web.Fail(err)
	}
	pages.Toast(r, "Moved %s from %s to %s", pages.Money(form.Amount, from.Currency), from.Name, to.Name)
	return web.Back()
}
