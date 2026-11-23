package ledger

import (
	"database/sql"
	"fmt"
	"time"
)

type Transaction struct {
	ID         int64  `json:"id"`
	AccountID  int64  `json:"account_id"`
	CategoryID *int64 `json:"category_id"`
	Amount     int64  `json:"amount"`
	Currency   string `json:"currency"`
	Date       string `json:"date"`
	Payee      string `json:"payee"`
	Memo       string `json:"memo"`
	Kind       string `json:"kind"`
	TransferID *int64 `json:"transfer_id,omitempty"`
}

func (s *Store) AddTransaction(userID int64, t Transaction) (*Transaction, error) {
	acct, err := s.GetAccount(userID, t.AccountID)
	if err != nil {
		return nil, err
	}
	if t.Currency == "" {
		t.Currency = acct.Currency
	}
	if t.Currency != acct.Currency {
		return nil, fmt.Errorf("transaction currency must match account")
	}
	if t.Date == "" {
		t.Date = time.Now().In(laPaz()).Format("2006-01-02")
	}
	if t.Kind == "" {
		if t.Amount < 0 {
			t.Kind = "outflow"
		} else {
			t.Kind = "inflow"
		}
	}
	if t.Kind == "outflow" && t.CategoryID == nil {
		return nil, fmt.Errorf("outflow needs a category")
	}
	if t.CategoryID != nil {
		cat, err := s.GetCategory(userID, *t.CategoryID)
		if err != nil {
			return nil, err
		}
		if cat.Currency != t.Currency {
			return nil, fmt.Errorf("category currency must match account")
		}
	}
	res, err := s.db().Exec(
		`INSERT INTO transactions (user_id, account_id, category_id, amount, currency, date, payee, memo, kind, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, t.AccountID, t.CategoryID, t.Amount, t.Currency, t.Date, t.Payee, t.Memo, t.Kind, now(),
	)
	if err != nil {
		return nil, err
	}
	t.ID, _ = res.LastInsertId()
	return &t, nil
}

func (s *Store) ListTransactions(userID, accountID int64) ([]Transaction, error) {
	if _, err := s.GetAccount(userID, accountID); err != nil {
		return nil, err
	}
	rows, err := s.db().Query(
		`SELECT id, account_id, category_id, amount, currency, date, payee, memo, kind, transfer_id
		 FROM transactions WHERE user_id = ? AND account_id = ? ORDER BY date, id`,
		userID, accountID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Transaction
	for rows.Next() {
		var t Transaction
		var cat, xfer sql.NullInt64
		if err := rows.Scan(&t.ID, &t.AccountID, &cat, &t.Amount, &t.Currency, &t.Date, &t.Payee, &t.Memo, &t.Kind, &xfer); err != nil {
			return nil, err
		}
		if cat.Valid {
			t.CategoryID = &cat.Int64
		}
		if xfer.Valid {
			t.TransferID = &xfer.Int64
		}
		out = append(out, t)
	}
	if out == nil {
		out = []Transaction{}
	}
	return out, rows.Err()
}

func (s *Store) Transfer(userID, fromID, toID int64, amount int64, date, memo string) error {
	return s.TransferMemos(userID, fromID, toID, amount, date, memo, memo)
}

// TransferMemos is Transfer with a separate memo on each side, as YNAB keeps them.
func (s *Store) TransferMemos(userID, fromID, toID int64, amount int64, date, fromMemo, toMemo string) error {
	if amount <= 0 {
		return fmt.Errorf("transfer amount must be positive")
	}
	from, err := s.GetAccount(userID, fromID)
	if err != nil {
		return err
	}
	to, err := s.GetAccount(userID, toID)
	if err != nil {
		return err
	}
	if from.Currency != to.Currency {
		return fmt.Errorf("transfer must be same currency")
	}
	if date == "" {
		date = time.Now().In(laPaz()).Format("2006-01-02")
	}
	return s.InTx(func(s *Store) error {
		res, err := s.db().Exec(
			`INSERT INTO transactions (user_id, account_id, category_id, amount, currency, date, payee, memo, kind, created_at)
			 VALUES (?, ?, NULL, ?, ?, ?, ?, ?, 'transfer', ?)`,
			userID, fromID, -amount, from.Currency, date, to.Name, fromMemo, now(),
		)
		if err != nil {
			return err
		}
		id1, _ := res.LastInsertId()
		res, err = s.db().Exec(
			`INSERT INTO transactions (user_id, account_id, category_id, amount, currency, date, payee, memo, kind, transfer_id, created_at)
			 VALUES (?, ?, NULL, ?, ?, ?, ?, ?, 'transfer', ?, ?)`,
			userID, toID, amount, to.Currency, date, from.Name, toMemo, id1, now(),
		)
		if err != nil {
			return err
		}
		id2, _ := res.LastInsertId()
		_, err = s.db().Exec(`UPDATE transactions SET transfer_id = ? WHERE id = ? AND user_id = ?`, id2, id1, userID)
		return err
	})
}

func (s *Store) Reconcile(userID, accountID int64, target int64, date string) error {
	acct, err := s.GetAccount(userID, accountID)
	if err != nil {
		return err
	}
	diff := target - acct.Balance
	if diff == 0 {
		return nil
	}
	if date == "" {
		date = time.Now().In(laPaz()).Format("2006-01-02")
	}
	_, err = s.db().Exec(
		`INSERT INTO transactions (user_id, account_id, category_id, amount, currency, date, payee, memo, kind, created_at)
		 VALUES (?, ?, NULL, ?, ?, ?, '', 'Reconciliation', 'adjustment', ?)`,
		userID, accountID, diff, acct.Currency, date, now(),
	)
	return err
}
