package ledger

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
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

func (s *Store) InsertDraft(userID int64, raw string, amount *int64, currency *string, accountID, suggested *int64, parseErr *string) (*Draft, error) {
	if accountID != nil {
		if _, err := s.GetAccount(userID, *accountID); err != nil {
			return nil, err
		}
	}
	nows := now()
	res, err := s.db().Exec(
		`INSERT INTO drafts (user_id, raw_text, amount, currency, account_id, suggested_category_id, parse_error, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, 'pending', ?)`,
		userID, raw, amount, currency, accountID, suggested, parseErr, nows,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.GetDraft(userID, id)
}

func (s *Store) GetDraft(userID, id int64) (*Draft, error) {
	var d Draft
	var amount sql.NullInt64
	var cur, perr sql.NullString
	var acct, sug sql.NullInt64
	err := s.db().QueryRow(
		`SELECT id, raw_text, amount, currency, account_id, suggested_category_id, parse_error, status, created_at
		 FROM drafts WHERE id = ? AND user_id = ?`, id, userID,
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

func (s *Store) ListDrafts(userID int64) ([]Draft, error) {
	rows, err := s.db().Query(
		`SELECT id FROM drafts WHERE user_id = ? AND status = 'pending' ORDER BY id`, userID,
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
		d, err := s.GetDraft(userID, id)
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, nil
}

func (s *Store) DeleteDraft(userID, id int64) error {
	res, err := s.db().Exec(`DELETE FROM drafts WHERE id = ? AND user_id = ? AND status = 'pending'`, id, userID)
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
	// ReadyToAssign is the category currency's unassigned money: covering from
	// it is POST /v1/assign into the overspent category.
	ReadyToAssign int64 `json:"ready_to_assign"`
}

func (s *Store) ConfirmDraft(userID, draftID, accountID, categoryID, amount int64, date, payee, memo string, coverFrom *int64) (*ConfirmResult, error) {
	d, err := s.GetDraft(userID, draftID)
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
	if strings.TrimSpace(memo) == "" {
		memo = d.RawText // keeps the note, and teaches Jev how this user files it
	}
	t, err := s.AddTransaction(userID, Transaction{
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
	if _, err := s.db().Exec(`UPDATE drafts SET status = 'posted' WHERE id = ? AND user_id = ?`, draftID, userID); err != nil {
		return nil, err
	}
	if _, err := s.db().Exec(`UPDATE transactions SET draft_id = ? WHERE id = ? AND user_id = ?`, draftID, t.ID, userID); err != nil {
		return nil, err
	}
	month := date[:7]
	if coverFrom != nil {
		avail, err := s.categoryAvailable(userID, categoryID, month)
		if err != nil {
			return nil, err
		}
		if avail < 0 {
			if err := s.Cover(userID, *coverFrom, categoryID, month, -avail); err != nil {
				return nil, err
			}
		}
	}
	return s.confirmView(userID, t, categoryID, month)
}

func (s *Store) confirmView(userID int64, t *Transaction, categoryID int64, month string) (*ConfirmResult, error) {
	avail, err := s.categoryAvailable(userID, categoryID, month)
	if err != nil {
		return nil, err
	}
	res := &ConfirmResult{Transaction: t, Overspent: avail < 0, Available: avail, CoverCandidates: []Category{}}
	if res.ReadyToAssign, err = s.ReadyToAssign(userID, t.Currency); err != nil {
		return nil, err
	}
	if avail < 0 {
		cats, err := s.ListCategories(userID)
		if err != nil {
			return nil, err
		}
		cat, err := s.GetCategory(userID, categoryID)
		if err != nil {
			return nil, err
		}
		for _, c := range cats {
			if c.ID == categoryID || c.Currency != cat.Currency {
				continue
			}
			c.Available, err = s.categoryAvailable(userID, c.ID, month)
			if err != nil {
				return nil, err
			}
			if c.Hidden && c.Available == 0 {
				continue // the plan does not show it, so neither does cover
			}
			res.CoverCandidates = append(res.CoverCandidates, c)
		}
	}
	return res, nil
}
