package api

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/actions"
	"app/internal/ledger"
	"app/internal/money"
	"app/services"
)

func CreateNote(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		Text      string  `json:"text"`
		AccountID *int64  `json:"account_id"`
		Currency  *string `json:"currency"`
	}](r)
	if bad != nil {
		return bad
	}
	res, err := actions.AddNote(r, budgetID(r), body.Text, body.AccountID, body.Currency)
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusCreated, res)
}

func ListDrafts(r *web.Request) *web.Response {
	ds, err := ledger.ListDrafts(r, budgetID(r))
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, ds)
}

func ConfirmDraft(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		AccountID           int64  `json:"account_id"`
		CategoryID          int64  `json:"category_id"`
		Amount              int64  `json:"amount"`
		Date                string `json:"date"`
		Payee               string `json:"payee"`
		Memo                string `json:"memo"`
		CoverFromCategoryID *int64 `json:"cover_from_category_id"`
	}](r)
	if bad != nil {
		return bad
	}
	res, err := ledger.ConfirmDraft(r, budgetID(r), pathID(r), body.AccountID, body.CategoryID, body.Amount, body.Date, body.Payee, body.Memo, body.CoverFromCategoryID)
	if err != nil {
		return Fail(err)
	}
	services.Capture(r, "draft_confirmed", map[string]any{"category_id": body.CategoryID, "account_id": body.AccountID, "overspent": res.Overspent, "source": "api"})
	return JSON(http.StatusOK, res)
}

func DeleteDraft(r *web.Request) *web.Response {
	if err := ledger.DeleteDraft(r, budgetID(r), pathID(r)); err != nil {
		return Fail(err)
	}
	services.Capture(r, "draft_dismissed", map[string]any{"source": "api"})
	return web.NoContent()
}

func SuggestCategory(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		Text     string `json:"text"`
		Currency string `json:"currency"`
	}](r)
	if bad != nil {
		return bad
	}
	cur, err := money.ParseCurrency(body.Currency)
	if err != nil {
		return Fail(err)
	}
	if strings.TrimSpace(body.Text) == "" {
		return Fail(fmt.Errorf("text is required"))
	}
	c := string(cur)
	return JSON(http.StatusOK, map[string]*int64{"category_id": actions.Suggest(r, budgetID(r), body.Text, &c)})
}
