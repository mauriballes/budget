package drafts

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	bid := pages.BudgetID(r)
	drafts, err := ledger.ListDrafts(r, bid)
	if err != nil {
		return web.Fail(err)
	}
	categories, err := pages.OrEmpty(ledger.ListCategories(r, bid))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Inbox/Index", inertia.Props{"drafts": drafts, "categories": categories})
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	bid := pages.BudgetID(r)
	draft, err := ledger.GetDraft(r, bid, id)
	if errors.Is(err, ledger.ErrNotFound) {
		return pages.NotFound("Draft not found.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if draft.Status != "pending" {
		draft = nil
	}
	groups, err := pages.Groups(r, bid, pages.Month(r))
	if err != nil {
		return web.Fail(err)
	}
	categories := []ledger.Category{}
	for _, g := range groups {
		categories = append(categories, g.Categories...)
	}
	return inertia.Render("Inbox/Show", inertia.Props{"id": id, "draft": draft, "categories": categories})
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.DeleteDraft(r, pages.BudgetID(r), id); err != nil {
		return pages.Invalid("draft", err)
	}
	services.Capture(r, "draft_dismissed", map[string]any{"source": "web"})
	pages.Toast(r, "Draft dismissed")
	return web.Redirect("/inbox")
}
