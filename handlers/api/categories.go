package api

import (
	"net/http"
	"time"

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
		GroupID int64  `json:"group_id"`
		Name    string `json:"name"`
		Hidden  *bool  `json:"hidden"`
	}](r)
	if bad != nil {
		return bad
	}
	uid, id := userID(r), pathID(r)
	if body.Hidden == nil || body.Name != "" || body.GroupID != 0 {
		if _, err := ledger.UpdateCategory(r, uid, id, body.GroupID, body.Name); err != nil {
			return Fail(err)
		}
	}
	if body.Hidden != nil {
		if err := ledger.SetCategoryHidden(r, uid, id, *body.Hidden); err != nil {
			return Fail(err)
		}
	}
	c, err := ledger.GetCategory(r, uid, id)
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
