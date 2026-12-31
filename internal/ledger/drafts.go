package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
)

type Draft struct {
	ID                  int64   `json:"id"`
	RawText             string  `json:"raw_text"`
	Amount              *int64  `json:"amount"`
	Currency            *string `json:"currency"`
	AccountID           *int64  `json:"account_id"`
	SuggestedCategoryID *int64  `json:"suggested_category_id"`
	ParseError          *string `json:"parse_error"`
	Status              string  `json:"status"`
	CreatedAt           string  `json:"created_at"`
}

func InsertDraft(ctx context.Context, budgetID int64, raw string, amount *int64, currency *string, accountID, suggested *int64, parseErr *string) (*Draft, error) {
	if accountID != nil {
		if _, err := GetAccount(ctx, budgetID, *accountID); err != nil {
			return nil, err
		}
	}
	nows := now()
	res, err := db.From(ctx).ExecContext(ctx,
		`INSERT INTO drafts (budget_id, raw_text, amount, currency, account_id, suggested_category_id, parse_error, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, 'pending', ?)`,
		budgetID, raw, amount, currency, accountID, suggested, parseErr, nows,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return GetDraft(ctx, budgetID, id)
}

func GetDraft(ctx context.Context, budgetID, id int64) (*Draft, error) {
	var d Draft
	var amount sql.NullInt64
	var cur, perr sql.NullString
	var acct, sug sql.NullInt64
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT id, raw_text, amount, currency, account_id, suggested_category_id, parse_error, status, created_at
		 FROM drafts WHERE id = ? AND budget_id = ?`, id, budgetID,
	).Scan(&d.ID, &d.RawText, &amount, &cur, &acct, &sug, &perr, &d.Status, &d.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if amount.Valid {
		d.Amount = &amount.Int64
	}
	if cur.Valid {
		d.Currency = &cur.String
	}
	if acct.Valid {
		d.AccountID = &acct.Int64
	}
	if sug.Valid {
		d.SuggestedCategoryID = &sug.Int64
	}
	if perr.Valid {
		d.ParseError = &perr.String
	}
	return &d, nil
}

func ListDrafts(ctx context.Context, budgetID int64) ([]Draft, error) {
	rows, err := db.From(ctx).QueryContext(ctx,
		`SELECT id FROM drafts WHERE budget_id = ? AND status = 'pending' ORDER BY id`, budgetID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := []Draft{}
	for _, id := range ids {
		d, err := GetDraft(ctx, budgetID, id)
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, nil
}

func DeleteDraft(ctx context.Context, budgetID, id int64) error {
	res, err := db.From(ctx).ExecContext(ctx, `DELETE FROM drafts WHERE id = ? AND budget_id = ? AND status = 'pending'`, id, budgetID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

type ConfirmResult struct {
	Transaction     *Transaction `json:"transaction"`
	Overspent       bool         `json:"overspent"`
	Available       int64        `json:"available"`
	CoverCandidates []Category   `json:"cover_candidates"`
	ReadyToAssign   int64        `json:"ready_to_assign"`
}

func ConfirmDraft(ctx context.Context, budgetID, draftID, accountID, categoryID, amount int64, date, payee, memo string, coverFrom *int64) (*ConfirmResult, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*ConfirmResult, error) {
		d, err := GetDraft(ctx, budgetID, draftID)
		if err != nil {
			return nil, err
		}
		if d.Status != "pending" {
			return nil, ErrConflict
		}
		if amount <= 0 {
			return nil, fmt.Errorf("amount must be positive")
		}
		if date == "" {
			date = time.Now().In(laPaz()).Format("2006-01-02")
		}
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return nil, fmt.Errorf("date must be YYYY-MM-DD")
		}
		month := date[:7]
		if strings.TrimSpace(memo) == "" {
			memo = d.RawText
		}
		t, err := AddTransaction(ctx, budgetID, Transaction{
			AccountID:  accountID,
			CategoryID: &categoryID,
			Amount:     -amount,
			Date:       date,
			Payee:      payee,
			Memo:       memo,
			Kind:       "outflow",
		})
		if err != nil {
			return nil, err
		}
		if _, err := db.From(ctx).ExecContext(ctx, `UPDATE drafts SET status = 'posted' WHERE id = ? AND budget_id = ?`, draftID, budgetID); err != nil {
			return nil, err
		}
		if _, err := db.From(ctx).ExecContext(ctx, `UPDATE transactions SET draft_id = ? WHERE id = ? AND budget_id = ?`, draftID, t.ID, budgetID); err != nil {
			return nil, err
		}
		if coverFrom != nil {
			avail, err := categoryAvailable(ctx, budgetID, categoryID, month)
			if err != nil {
				return nil, err
			}
			if avail < 0 {
				if err := Cover(ctx, budgetID, *coverFrom, categoryID, month, -avail); err != nil {
					return nil, err
				}
			}
		}
		return confirmView(ctx, budgetID, t, categoryID, month)
	})
}

func confirmView(ctx context.Context, budgetID int64, t *Transaction, categoryID int64, month string) (*ConfirmResult, error) {
	avail, err := categoryAvailable(ctx, budgetID, categoryID, month)
	if err != nil {
		return nil, err
	}
	res := &ConfirmResult{Transaction: t, Overspent: avail < 0, Available: avail, CoverCandidates: []Category{}}
	if res.ReadyToAssign, err = ReadyToAssign(ctx, budgetID, t.Currency); err != nil {
		return nil, err
	}
	if avail < 0 {
		cats, err := ListCategories(ctx, budgetID)
		if err != nil {
			return nil, err
		}
		cat, err := GetCategory(ctx, budgetID, categoryID)
		if err != nil {
			return nil, err
		}
		for _, c := range cats {
			if c.ID == categoryID || c.Currency != cat.Currency {
				continue
			}
			c.Available, err = categoryAvailable(ctx, budgetID, c.ID, month)
			if err != nil {
				return nil, err
			}
			if c.Hidden && c.Available == 0 {
				continue
			}
			res.CoverCandidates = append(res.CoverCandidates, c)
		}
	}
	return res, nil
}
