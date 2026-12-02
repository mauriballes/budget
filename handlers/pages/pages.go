package pages

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/internal/auth"
	"app/internal/ledger"
	"app/internal/money"
	"app/models"
)

func Share(r *web.Request) (inertia.Props, error) {
	month := Month(r)
	user := models.CurrentUser(r)
	if user == nil {
		return inertia.Props{"auth.user": nil, "month": month}, nil
	}
	return inertia.Props{
		"auth.user": map[string]any{"id": user.ID, "email": user.Email, "is_admin": user.IsAdmin},
		"month":     month,
		"accounts": inertia.Lazy(func(ctx context.Context) ([]ledger.Account, error) {
			return OrEmpty(ledger.ListAccounts(ctx, user.ID))
		}),
		"readyToAssign": inertia.Lazy(func(ctx context.Context) ([]money.Balance, error) {
			out := []money.Balance{}
			for _, cur := range []money.Currency{money.BOB, money.USD} {
				amount, err := ledger.ReadyToAssign(ctx, user.ID, string(cur))
				if err != nil {
					return nil, err
				}
				out = append(out, money.Balance{Currency: string(cur), Amount: amount})
			}
			return out, nil
		}),
		"inboxCount": inertia.Lazy(func(ctx context.Context) (int, error) {
			drafts, err := ledger.ListDrafts(ctx, user.ID)
			return len(drafts), err
		}),
	}, nil
}

func Month(r *web.Request) string {
	if m := r.URL.Query().Get("month"); len(m) == 7 {
		if _, err := time.Parse("2006-01", m); err == nil {
			return m
		}
	}
	return time.Now().In(actions.LaPaz()).Format("2006-01")
}

func Groups(ctx context.Context, userID int64, month string) ([]ledger.Group, error) {
	plan, err := ledger.MonthPlan(ctx, userID, month)
	if err != nil {
		return nil, err
	}
	return OrEmpty(plan.Groups, nil)
}

func NotFound(message string) *web.Response {
	return inertia.Render("Error", inertia.Props{"error": map[string]any{"status": http.StatusNotFound, "message": message}}).
		WithStatus(http.StatusNotFound)
}

func UserID(r *web.Request) int64 {
	return models.CurrentUser(r).ID
}

func Invalid(field string, err error) *web.Response {
	switch {
	case errors.Is(err, ledger.ErrNotFound), errors.Is(err, auth.ErrNotFound):
		return web.Invalid(field, "not found")
	case errors.Is(err, ledger.ErrConflict):
		return web.Invalid(field, "conflict")
	}
	return web.Invalid(field, err.Error())
}

func Toast(r *web.Request, format string, args ...any) {
	inertia.Flash(r, "success", fmt.Sprintf(format, args...))
}

func Money(minor int64, currency string) string {
	sign := ""
	if minor < 0 {
		sign, minor = "-", -minor
	}
	whole := strconv.FormatInt(minor/100, 10)
	var grouped strings.Builder
	for i, digit := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			grouped.WriteByte(',')
		}
		grouped.WriteRune(digit)
	}
	text := fmt.Sprintf("%s%s.%02d", sign, grouped.String(), minor%100)
	if currency != "" {
		text += " " + currency
	}
	return text
}

func OrEmpty[T any](items []T, err error) ([]T, error) {
	if items == nil {
		items = []T{}
	}
	return items, err
}
