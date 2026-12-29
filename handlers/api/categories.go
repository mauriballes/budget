package api

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/internal/ledger"
)

func ListCategories(r *web.Request) *web.Response {
	cats, err := ledger.ListCategories(r, userID(r))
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
	g, err := ledger.CreateGroup(r, userID(r), body.Name)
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
	g, err := ledger.RenameGroup(r, userID(r), pathID(r), body.Name)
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
	c, err := ledger.CreateCategory(r, userID(r), body.GroupID, body.Name, body.Currency)
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusCreated, c)
}

func UpdateCategory(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		GroupID *int64  `json:"group_id"`
		Name    *string `json:"name"`
		Hidden  *bool   `json:"hidden"`
		Target  *int64  `json:"target"`
		DueDay  *int64  `json:"due_day"`
	}](r)
	if bad != nil {
		return bad
	}
	uid, id := userID(r), pathID(r)
	var c *ledger.Category
	err := db.Transaction(r, func(ctx context.Context) error {
		current, err := ledger.GetCategory(ctx, uid, id)
		if err != nil {
			return err
		}
		if body.Name != nil || body.GroupID != nil || body.Target != nil || body.DueDay != nil {
			name, groupID, target, dueDay := current.Name, current.GroupID, current.Target, current.DueDay
			if body.Name != nil {
				name = *body.Name
			}
			if body.GroupID != nil {
				groupID = *body.GroupID
			}
			if body.Target != nil {
				target = *body.Target
				if target == 0 {
					dueDay = 0
				}
			}
			if body.DueDay != nil {
				dueDay = *body.DueDay
			}
			if _, err := ledger.UpdateCategory(ctx, uid, id, groupID, name, target, dueDay); err != nil {
				return err
			}
		}
		if body.Hidden != nil {
			if err := ledger.SetCategoryHidden(ctx, uid, id, *body.Hidden); err != nil {
				return err
			}
		}
		c, err = ledger.GetCategory(ctx, uid, id)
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
	if err := ledger.Assign(r, userID(r), body.CategoryID, body.Month, body.Amount); err != nil {
		return Fail(err)
	}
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
	if err := ledger.Cover(r, userID(r), body.FromCategoryID, body.ToCategoryID, body.Month, body.Amount); err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func Plan(r *web.Request) *web.Response {
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().In(actions.LaPaz()).Format("2006-01")
	}
	p, err := ledger.MonthPlan(r, userID(r), month)
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, p)
}
