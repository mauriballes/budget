package ledger

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"go.laravel.com/db"

	"app/internal/money"
)

const ReadyToAssignPlace = 0

var ErrPlanChanged = errors.New("nothing was saved: your balances changed while this page was open. Review your moves and apply them again.")

type Move struct {
	From   int64 `json:"from"`
	To     int64 `json:"to"`
	Amount int64 `json:"amount"`
}

func PlanFingerprint(plan *Plan, currency string) (string, error) {
	var readyToAssign int64
	for _, b := range plan.ReadyToAssign {
		if b.Currency == currency {
			readyToAssign = b.Amount
		}
	}
	seen, err := json.Marshal([]any{plan.Month, currency, readyToAssign, categoriesIn(plan, currency)})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(seen)
	return hex.EncodeToString(sum[:]), nil
}

func categoriesIn(plan *Plan, currency string) []Category {
	var out []Category
	for _, g := range plan.Groups {
		for _, c := range g.Categories {
			if c.Currency == currency {
				out = append(out, c)
			}
		}
	}
	return out
}

func Rebalance(ctx context.Context, budgetID int64, month, currency, fingerprint string, moves []Move) error {
	if _, err := money.ParseCurrency(currency); err != nil {
		return err
	}
	if len(moves) == 0 {
		return fmt.Errorf("there are no moves to apply")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		plan, err := MonthPlan(ctx, budgetID, month)
		if err != nil {
			return err
		}
		current, err := PlanFingerprint(plan, currency)
		if err != nil {
			return err
		}
		if current != fingerprint {
			return ErrPlanChanged
		}
		places := map[int64]bool{ReadyToAssignPlace: true}
		for _, c := range categoriesIn(plan, currency) {
			places[c.ID] = true
		}
		for _, m := range moves {
			if !places[m.From] || !places[m.To] {
				return ErrNotFound
			}
			if err := saveMove(ctx, budgetID, month, m); err != nil {
				return err
			}
		}
		return nil
	})
}

func saveMove(ctx context.Context, budgetID int64, month string, m Move) error {
	switch {
	case m.Amount <= 0:
		return fmt.Errorf("amount must be more than zero")
	case m.From == m.To:
		return fmt.Errorf("a move needs two different places")
	case m.From == ReadyToAssignPlace:
		return Assign(ctx, budgetID, m.To, month, m.Amount)
	case m.To == ReadyToAssignPlace:
		return Assign(ctx, budgetID, m.From, month, -m.Amount)
	}
	return Cover(ctx, budgetID, m.From, m.To, month, m.Amount)
}
