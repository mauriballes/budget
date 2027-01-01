package rebalances

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
	"app/internal/money"
)

type Draft struct {
	Month       string        `json:"month"`
	Currency    string        `json:"currency"`
	Fingerprint string        `json:"fingerprint"`
	Moves       []ledger.Move `json:"moves"`
}

func Show(r *web.Request) *web.Response {
	plan, err := ledger.MonthPlan(r, pages.BudgetID(r), pages.Month(r))
	if err != nil {
		return web.Fail(err)
	}
	fingerprints := map[string]string{}
	for _, currency := range []money.Currency{money.BOB, money.USD} {
		fingerprints[string(currency)], err = ledger.PlanFingerprint(plan, string(currency))
		if err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("Rebalance", inertia.Props{
		"groups":       plan.Groups,
		"balances":     plan.ReadyToAssign,
		"fingerprints": fingerprints,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[Draft]()
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.Rebalance(r, pages.BudgetID(r), form.Month, form.Currency, form.Fingerprint, form.Moves); err != nil {
		return pages.Invalid("moves", err)
	}
	noun := "moves"
	if len(form.Moves) == 1 {
		noun = "move"
	}
	pages.Toast(r, "Applied %d %s in %s", len(form.Moves), noun, form.Currency)
	return web.Back()
}
