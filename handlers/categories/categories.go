package categories

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
)

type NewCategory struct {
	GroupID  int64  `json:"group_id"`
	Name     string `json:"name"`
	Currency string `json:"currency"`
}

type CategoryChange struct {
	GroupID  int64  `json:"group_id"`
	Name     string `json:"name"`
	Hidden   *bool  `json:"hidden"`
	Target   int64  `json:"target"`
	DueDay   int64  `json:"due_day"`
	Goal     int64  `json:"goal"`
	GoalDate string `json:"goal_date"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[NewCategory]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := ledger.CreateCategory(r, pages.BudgetID(r), form.GroupID, form.Name, form.Currency); err != nil {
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
	form, err := r.Bind[CategoryChange]()
	if err != nil {
		return web.Fail(err)
	}
	bid := pages.BudgetID(r)
	if form.Hidden != nil {
		if err := ledger.SetCategoryHidden(r, bid, id, *form.Hidden); err != nil {
			return pages.Invalid("hidden", err)
		}
		return web.Back()
	}
	edit := ledger.CategoryEdit{
		GroupID: form.GroupID, Name: form.Name,
		Target: form.Target, DueDay: form.DueDay,
		Goal: form.Goal, GoalDate: form.GoalDate,
	}
	if _, err := ledger.UpdateCategory(r, bid, id, edit); err != nil {
		return pages.Invalid("name", err)
	}
	return web.Back()
}
