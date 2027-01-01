package api

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/internal/ledger"
	"app/services"
)

func ListCategories(r *web.Request) *web.Response {
	cats, err := ledger.ListCategories(r, budgetID(r))
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, cats)
}

func CreateGroup(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		Name string `json:"name"`
	}](r)
	if bad != nil {
		return bad
	}
	g, err := ledger.CreateGroup(r, budgetID(r), body.Name)
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusCreated, g)
}

func RenameGroup(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		Name string `json:"name"`
	}](r)
	if bad != nil {
		return bad
	}
	g, err := ledger.RenameGroup(r, budgetID(r), pathID(r), body.Name)
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, g)
}

func CreateCategory(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		GroupID  int64  `json:"group_id"`
		Name     string `json:"name"`
		Currency string `json:"currency"`
	}](r)
	if bad != nil {
		return bad
	}
	c, err := ledger.CreateCategory(r, budgetID(r), body.GroupID, body.Name, body.Currency)
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusCreated, c)
}

func UpdateCategory(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		GroupID  *int64  `json:"group_id"`
		Name     *string `json:"name"`
		Hidden   *bool   `json:"hidden"`
		Target   *int64  `json:"target"`
		DueDay   *int64  `json:"due_day"`
		Goal     *int64  `json:"goal"`
		GoalDate *string `json:"goal_date"`
	}](r)
	if bad != nil {
		return bad
	}
	bid, id := budgetID(r), pathID(r)
	var c *ledger.Category
	err := db.Transaction(r, func(ctx context.Context) error {
		current, err := ledger.GetCategory(ctx, bid, id)
		if err != nil {
			return err
		}
		edit := ledger.CategoryEdit{
			GroupID: current.GroupID, Name: current.Name,
			Target: current.Target, DueDay: current.DueDay,
			Goal: current.Goal, GoalDate: current.GoalDate,
		}
		before := edit
		if body.Name != nil {
			edit.Name = *body.Name
		}
		if body.GroupID != nil {
			edit.GroupID = *body.GroupID
		}
		if body.Target != nil {
			edit.Target = *body.Target
			if edit.Target == 0 {
				edit.DueDay = 0
			}
		}
		if body.DueDay != nil {
			edit.DueDay = *body.DueDay
		}
		if body.Goal != nil {
			edit.Goal = *body.Goal
			if edit.Goal == 0 {
				edit.GoalDate = ""
			}
		}
		if body.GoalDate != nil {
			edit.GoalDate = *body.GoalDate
		}
		if edit != before {
			if _, err := ledger.UpdateCategory(ctx, bid, id, edit); err != nil {
				return err
			}
		}
		if body.Hidden != nil {
			if err := ledger.SetCategoryHidden(ctx, bid, id, *body.Hidden); err != nil {
				return err
			}
		}
		c, err = ledger.GetCategory(ctx, bid, id)
		return err
	})
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, c)
}

func Assign(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		CategoryID int64  `json:"category_id"`
		Month      string `json:"month"`
		Amount     int64  `json:"amount"`
	}](r)
	if bad != nil {
		return bad
	}
	if err := ledger.Assign(r, budgetID(r), body.CategoryID, body.Month, body.Amount); err != nil {
		return Fail(err)
	}
	services.Capture(r, "budget_assigned", map[string]any{"category_id": body.CategoryID, "month": body.Month, "is_cover": false, "is_withdrawal": body.Amount < 0, "source": "api"})
	return JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func Cover(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		FromCategoryID int64  `json:"from_category_id"`
		ToCategoryID   int64  `json:"to_category_id"`
		Month          string `json:"month"`
		Amount         int64  `json:"amount"`
	}](r)
	if bad != nil {
		return bad
	}
	if err := ledger.Cover(r, budgetID(r), body.FromCategoryID, body.ToCategoryID, body.Month, body.Amount); err != nil {
		return Fail(err)
	}
	services.Capture(r, "category_covered", map[string]any{"from_category_id": body.FromCategoryID, "to_category_id": body.ToCategoryID, "month": body.Month, "source": "api"})
	return JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func Plan(r *web.Request) *web.Response {
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().In(actions.LaPaz()).Format("2006-01")
	}
	p, err := ledger.MonthPlan(r, budgetID(r), month)
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, p)
}
