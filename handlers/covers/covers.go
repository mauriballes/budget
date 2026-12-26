package covers

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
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
	uid := pages.UserID(r)
	if err := ledger.Cover(r, uid, form.FromCategoryID, form.ToCategoryID, form.Month, form.Amount); err != nil {
		return pages.Invalid("from_category_id", err)
	}
	from, err := ledger.GetCategory(r, uid, form.FromCategoryID)
	if err != nil {
		return web.Fail(err)
	}
	to, err := ledger.GetCategory(r, uid, form.ToCategoryID)
	if err != nil {
		return web.Fail(err)
	}
	pages.Toast(r, "Moved %s from %s to %s", pages.Money(form.Amount, from.Currency), from.Name, to.Name)
	return web.Back()
}
