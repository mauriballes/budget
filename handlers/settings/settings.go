package settings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/auth"
	"app/internal/ledger"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	groups, err := pages.Groups(r, pages.BudgetID(r), pages.Month(r))
	if err != nil {
		return web.Fail(err)
	}
	tokens, err := pages.OrEmpty(auth.ListTokens(r, pages.UserID(r)))
	if err != nil {
		return web.Fail(err)
	}
	deleted, err := ledger.ListDeletedBudgets(r, pages.UserID(r))
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"groups": groups, "tokens": tokens, "deletedBudgets": deleted}
	if budget := models.CurrentBudget(r); budget.Access == ledger.AccessOwner {
		if props["members"], err = ledger.ListMembers(r, budget.ID); err != nil {
			return web.Fail(err)
		}
		if props["invitations"], err = ledger.ListInvitations(r, budget.ID); err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("Settings", props)
}
