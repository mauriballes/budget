package ledger

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mauriballes/budget/internal/money"
)

type Account struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Currency string `json:"currency"`
	Balance  int64  `json:"balance"`
	Closed   bool   `json:"closed"`
}

func (s *Store) CreateAccount(userID int64, name, typ, currency string, starting int64, date string) (*Account, error) {
	c, err := money.ParseCurrency(currency)
	if err != nil {
		return nil, err
	}
	if typ != "checking" && typ != "savings" && typ != "cash" {
		return nil, fmt.Errorf("account type must be checking, savings, or cash")
	}
	if date == "" {
		date = time.Now().In(laPaz()).Format("2006-01-02")
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(
		`INSERT INTO accounts (user_id, name, type, currency, created_at) VALUES (?, ?, ?, ?, ?)`,
		userID, name, typ, string(c), now(),
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	if starting != 0 {
		if _, err := tx.Exec(
			`INSERT INTO transactions (user_id, account_id, category_id, amount, currency, date, payee, memo, kind, created_at)
			 VALUES (?, ?, NULL, ?, ?, ?, '', 'Starting balance', 'inflow', ?)`,
			userID, id, starting, string(c), date, now(),
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &Account{ID: id, Name: name, Type: typ, Currency: string(c), Balance: starting}, nil
}

func (s *Store) ListAccounts(userID int64) ([]Account, error) {
	rows, err := s.DB.Query(`SELECT id, name, type, currency, closed FROM accounts WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Account
	for rows.Next() {
		var a Account
		if err := rows.Scan(&a.ID, &a.Name, &a.Type, &a.Currency, &a.Closed); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Balance, err = s.accountBalance(userID, out[i].ID)
		if err != nil {
			return nil, err
		}
	}
	if out == nil {
		out = []Account{}
	}
	return out, nil
}

func (s *Store) accountBalance(userID, accountID int64) (int64, error) {
	var n sql.NullInt64
	err := s.DB.QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE user_id = ? AND account_id = ?`,
		userID, accountID,
	).Scan(&n)
	return n.Int64, err
}

func (s *Store) GetAccount(userID, id int64) (*Account, error) {
	var a Account
	err := s.DB.QueryRow(
		`SELECT id, name, type, currency, closed FROM accounts WHERE id = ? AND user_id = ?`, id, userID,
	).Scan(&a.ID, &a.Name, &a.Type, &a.Currency, &a.Closed)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	a.Balance, err = s.accountBalance(userID, a.ID)
	return &a, err
}

// SetAccountClosed closes or reopens an account. Like YNAB, only an account
// with a zero balance can close; closing never moves money.
func (s *Store) SetAccountClosed(userID, accountID int64, closed bool) (*Account, error) {
	a, err := s.GetAccount(userID, accountID)
	if err != nil {
		return nil, err
	}
	if closed && a.Balance != 0 {
		return nil, fmt.Errorf("only an account with a zero balance can be closed")
	}
	if _, err := s.DB.Exec(`UPDATE accounts SET closed = ? WHERE id = ? AND user_id = ?`, closed, accountID, userID); err != nil {
		return nil, err
	}
	a.Closed = closed
	return a, nil
}
