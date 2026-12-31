package plan

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
)

type Activity struct {
	CategoryID   int64                `json:"category_id"`
	Transactions []ledger.Transaction `json:"transactions"`
}

func Show(r *web.Request) *web.Response {
	bid, month := pages.BudgetID(r), pages.Month(r)
	groups, err := pages.Groups(r, bid, month)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Plan", inertia.Props{
		"groups": groups,
		"due": inertia.Lazy(func(ctx context.Context) ([]ledger.DuePayment, error) {
			return ledger.DuePayments(ctx, bid, time.Now())
		}),
		"activity": inertia.Optional(func(ctx context.Context) (*Activity, error) {
			id, err := strconv.ParseInt(r.URL.Query().Get("activity"), 10, 64)
			if err != nil {
				return nil, nil
			}
			transactions, err := ledger.CategoryActivity(ctx, bid, id, month)
			return &Activity{CategoryID: id, Transactions: transactions}, err
		}),
	})
}
