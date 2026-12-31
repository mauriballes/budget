package models

import (
	"context"

	"app/internal/ledger"
)

type budgetKey struct{}

func WithBudget(ctx context.Context, budget *ledger.Budget) context.Context {
	return context.WithValue(ctx, budgetKey{}, budget)
}

func CurrentBudget(ctx context.Context) *ledger.Budget {
	budget, _ := ctx.Value(budgetKey{}).(*ledger.Budget)
	return budget
}
