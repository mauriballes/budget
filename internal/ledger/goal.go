package ledger

import (
	"context"
	"fmt"
	"time"
)

const wholeUnit = 100

type GoalProgress struct {
	Saved  int64 `json:"saved"`
	ToGo   int64 `json:"to_go"`
	Needed int64 `json:"needed"`
}

type goalStart struct {
	month          string
	activityBefore int64
	assignedBefore int64
}

func startGoal(ctx context.Context, budgetID, categoryID int64, month string) (goalStart, error) {
	available, err := categoryAvailable(ctx, budgetID, categoryID, month)
	if err != nil {
		return goalStart{}, err
	}
	assigned, err := assignedThrough(ctx, budgetID, categoryID, month)
	if err != nil {
		return goalStart{}, err
	}
	inMonth, err := assignedInMonth(ctx, budgetID, categoryID, month)
	return goalStart{month: month, activityBefore: available - assigned, assignedBefore: inMonth}, err
}

func goalProgress(ctx context.Context, budgetID int64, c *Category, month string) (*GoalProgress, error) {
	if c.Goal == 0 || month < c.goalStart.month {
		return nil, nil
	}
	assigned, err := assignedThrough(ctx, budgetID, c.ID, month)
	if err != nil {
		return nil, err
	}
	saved := assigned + c.goalStart.activityBefore
	progress := &GoalProgress{Saved: saved, ToGo: max(c.Goal-saved, 0)}
	if c.GoalDate == "" {
		return progress, nil
	}
	addedThisMonth := c.Assigned
	if month == c.goalStart.month {
		addedThisMonth -= c.goalStart.assignedBefore
	}
	months := monthsThrough(month, c.GoalDate[:7])
	share := roundUp(c.Goal-saved+addedThisMonth, months*wholeUnit) / months
	progress.Needed = min(max(share-addedThisMonth, 0), progress.ToGo)
	return progress, nil
}

func roundUp(n, step int64) int64 {
	if n <= 0 {
		return 0
	}
	return (n + step - 1) / step * step
}

func monthsThrough(from, to string) int64 {
	a, _ := time.Parse("2006-01", from)
	b, _ := time.Parse("2006-01", to)
	return max(int64((b.Year()-a.Year())*12+int(b.Month())-int(a.Month())+1), 1)
}

func validateGoal(current *Category, edit CategoryEdit, today string) error {
	if edit.Goal < 0 {
		return fmt.Errorf("goal can't be negative")
	}
	if edit.Goal > 0 && edit.Target > 0 {
		return fmt.Errorf("a category has a monthly target or a goal, not both")
	}
	if edit.GoalDate == "" {
		return nil
	}
	if edit.Goal == 0 {
		return fmt.Errorf("a goal date needs a goal")
	}
	if _, err := time.Parse("2006-01-02", edit.GoalDate); err != nil {
		return fmt.Errorf("goal date must be YYYY-MM-DD")
	}
	if edit.GoalDate != current.GoalDate && edit.GoalDate < today {
		return fmt.Errorf("goal date can't be in the past")
	}
	return nil
}
