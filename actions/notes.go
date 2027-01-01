package actions

import (
	"app/internal/ledger"
	"app/internal/money"
	"app/internal/notes"
	"app/services"
	"context"
	"fmt"
	"strings"
	"time"
)

func AddNote(ctx context.Context, budgetID int64, text string, accountID *int64, currency *string) (*NoteResponse, error) {
	amount, cur, perr := notes.Parse(text, currency)
	if cur == nil && accountID != nil {
		if a, err := ledger.GetAccount(ctx, budgetID, *accountID); err == nil {
			c := a.Currency
			cur = &c
			if perr != nil && *perr == "could not detect currency" {
				perr = nil
			}
		}
	}
	var suggested *int64
	if strings.TrimSpace(text) != "" {
		suggested = Suggest(ctx, budgetID, text, cur)
	}
	if cur == nil && suggested != nil {
		if c, err := ledger.GetCategory(ctx, budgetID, *suggested); err == nil {
			cc := c.Currency
			cur = &cc
			if perr != nil && *perr == "could not detect currency" {
				perr = nil
			}
		}
	}
	d, err := ledger.InsertDraft(ctx, budgetID, text, amount, cur, accountID, suggested, perr)
	if err != nil {
		return nil, err
	}
	services.Capture(ctx, "draft_note_added", map[string]any{
		"budget_id":          budgetID,
		"category_suggested": suggested != nil,
		"amount_parsed":      perr == nil,
		"has_account":        accountID != nil,
	})
	return &NoteResponse{Draft: d, Category: noteCategory(ctx, budgetID, d)}, nil
}

type NoteResponse struct {
	*ledger.Draft
	Category *NoteCategory `json:"category"`
}

type NoteCategory struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Currency       string `json:"currency"`
	Month          string `json:"month"`
	Available      int64  `json:"available"`
	AvailableAfter *int64 `json:"available_after"`
	Empty          bool   `json:"empty"`
	ReadyToAssign  int64  `json:"ready_to_assign"`
	Notice         string `json:"notice"`
}

func noteCategory(ctx context.Context, budgetID int64, d *ledger.Draft) *NoteCategory {
	if d.SuggestedCategoryID == nil {
		return nil
	}
	c, err := ledger.GetCategory(ctx, budgetID, *d.SuggestedCategoryID)
	if err != nil {
		return nil
	}
	month := time.Now().In(LaPaz()).Format("2006-01")
	avail, err := ledger.CategoryAvailable(ctx, budgetID, c.ID, month)
	if err != nil {
		return nil
	}
	rta, err := ledger.ReadyToAssign(ctx, budgetID, c.Currency)
	if err != nil {
		return nil
	}
	nc := &NoteCategory{ID: c.ID, Name: c.Name, Currency: c.Currency, Month: month, Available: avail, ReadyToAssign: rta}
	left := avail
	if d.Amount != nil {
		after := avail - *d.Amount
		nc.AvailableAfter = &after
		left = after
	}
	nc.Empty = left <= 0
	f := func(n int64) string { return money.Format(n) + " " + c.Currency }
	switch {
	case !nc.Empty:
		nc.Notice = fmt.Sprintf("Draft saved under %s; %s available this month.", c.Name, f(left))
	case avail <= 0:
		nc.Notice = fmt.Sprintf("Draft saved under %s, but it has no money this month (%s). You can assign from Ready to Assign (%s) when you confirm.", c.Name, f(avail), f(rta))
	case left == 0:
		nc.Notice = fmt.Sprintf("Draft saved under %s; this spend uses the last of it, so nothing is left this month. Ready to Assign has %s.", c.Name, f(rta))
	default:
		nc.Notice = fmt.Sprintf("Draft saved under %s, but this spend overspends it by %s. You can assign from Ready to Assign (%s) when you confirm.", c.Name, f(-left), f(rta))
	}
	return nc
}

func Suggest(ctx context.Context, budgetID int64, text string, currency *string) *int64 {
	classifier := services.From(ctx).Classifier
	if classifier == nil {
		return nil
	}
	cats, err := ledger.ListCategories(ctx, budgetID)
	if err != nil {
		return nil
	}
	members, err := ledger.ListMembers(ctx, budgetID)
	if err != nil {
		return nil
	}
	payees := map[int64][]string{}
	if len(members) == 0 {
		if payees, err = ledger.TopPayees(ctx, budgetID, 8); err != nil {
			return nil
		}
	}
	criteria := map[string]string{}
	byName := map[string]int64{}
	ambiguous := map[string]bool{}
	add := func(key string, id int64) {
		if old, ok := byName[key]; ok && old != id {
			ambiguous[key] = true
		}
		byName[key] = id
	}
	for _, c := range cats {
		if c.Hidden || (currency != nil && c.Currency != *currency) {
			continue
		}
		label := fmt.Sprintf("%s (%s)", c.Name, c.Currency)
		criteria[label] = c.Name + " expenses in " + c.Currency
		if p := payees[c.ID]; len(p) > 0 {
			criteria[label] += ". Past examples: " + strings.Join(p, ", ")
		}
		add(label, c.ID)
		add(c.Name, c.ID)
	}
	if len(criteria) == 0 {
		return nil
	}
	choice, err := classifier.Classify(text, criteria)
	if err != nil {
		return nil
	}
	if id, ok := byName[choice]; ok && !ambiguous[choice] {
		return &id
	}
	return nil
}

func LaPaz() *time.Location {
	if loc, err := time.LoadLocation("America/La_Paz"); err == nil {
		return loc
	}
	return time.FixedZone("America/La_Paz", -4*3600)
}
