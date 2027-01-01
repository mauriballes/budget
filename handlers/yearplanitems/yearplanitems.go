package yearplanitems

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
)

type Item struct {
	CategoryID *int64 `json:"category_id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Amount     int64  `json:"amount"`
	StartMonth string `json:"start_month"`
	EndMonth   string `json:"end_month"`
}

func Store(r *web.Request) *web.Response {
	planID, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[Item]()
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.AddYearItem(r, pages.BudgetID(r), planID, ledger.YearItemEdit(form)); err != nil {
		return pages.Invalid("item", err)
	}
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[Item]()
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.UpdateYearItem(r, pages.BudgetID(r), id, ledger.YearItemEdit(form)); err != nil {
		return pages.Invalid("item", err)
	}
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.DeleteYearItem(r, pages.BudgetID(r), id); err != nil {
		return pages.Invalid("item", err)
	}
	return web.Back()
}
