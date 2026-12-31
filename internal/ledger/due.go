package ledger

import (
	"context"
	"fmt"
	"sort"
	"time"
)

const dueSoonDays = 7

type DuePayment struct {
	CategoryID int64  `json:"category_id"`
	Name       string `json:"name"`
	Currency   string `json:"currency"`
	Missing    int64  `json:"missing"`
	Date       string `json:"date"`
}

func DuePayments(ctx context.Context, budgetID int64, today time.Time) ([]DuePayment, error) {
	today = today.In(laPaz())
	horizon := today.AddDate(0, 0, dueSoonDays)
	months := []string{today.Format("2006-01")}
	if next := horizon.Format("2006-01"); next != months[0] {
		months = append(months, next)
	}
	categories, err := ListCategories(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	due := []DuePayment{}
	for _, c := range categories {
		if c.Hidden || c.DueDay == 0 {
			continue
		}
		for _, month := range months {
			date := dueDate(month, c.DueDay)
			if date > horizon.Format("2006-01-02") {
				continue
			}
			assigned, err := assignedInMonth(ctx, budgetID, c.ID, month)
			if err != nil {
				return nil, err
			}
			if assigned >= c.Target {
				continue
			}
			due = append(due, DuePayment{CategoryID: c.ID, Name: c.Name, Currency: c.Currency, Missing: c.Target - assigned, Date: date})
		}
	}
	sort.SliceStable(due, func(i, j int) bool { return due[i].Date < due[j].Date })
	return due, nil
}

func dueDate(month string, day int64) string {
	if day == 0 {
		return ""
	}
	return min(fmt.Sprintf("%s-%02d", month, day), monthEnd(month))
}
