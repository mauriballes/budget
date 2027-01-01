package reflections

import (
	"errors"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
	"app/internal/money"
)

func Index(r *web.Request) *web.Response {
	query := r.URL.Query()
	currency, err := money.ParseCurrency(query.Get("currency"))
	if err != nil {
		currency = ""
	}
	reflection, err := ledger.Reflect(r, pages.BudgetID(r), string(currency), query.Get("month"), time.Now())
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Reflect/Index", inertia.Props{
		"reflection": reflection, "period": reflection.Period, "month": reflection.Period.Month,
	})
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	category, err := ledger.ReflectCategory(r, pages.BudgetID(r), id, r.URL.Query().Get("month"), time.Now())
	if errors.Is(err, ledger.ErrNotFound) {
		return pages.NotFound("Category not found.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Reflect/Category", inertia.Props{
		"category": category, "period": category.Period, "month": category.Period.Month,
	})
}
