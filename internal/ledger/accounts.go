package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"app/internal/money"

	"go.laravel.com/db"
)

type Account struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Currency string `json:"currency"`
	Balance  int64  `json:"balance"`
	Closed   bool   `json:"closed"`
}

func CreateAccount(ctx context.Context, userID int64, name, typ, currency string, starting int64, date string) (*Account, error) {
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
	var id int64
	err = db.Transaction(ctx, func(ctx context.Context) error {
		res, err := db.From(ctx).ExecContext(ctx,
			`INSERT INTO accounts (user_id, name, type, currency, created_at) VALUES (?, ?, ?, ?, ?)`,
			userID, name, typ, string(c), now(),
		)
		if err != nil {
			return err
		}
		id, _ = res.LastInsertId()
		if starting == 0 {
			return nil
		}
		_, err = db.From(ctx).ExecContext(ctx,
			`INSERT INTO transactions (user_id, account_id, category_id, amount, currency, date, payee, memo, kind, created_at)
			 VALUES (?, ?, NULL, ?, ?, ?, '', 'Starting balance', 'inflow', ?)`,
			userID, id, starting, string(c), date, now(),
		)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &Account{ID: id, Name: name, Type: typ, Currency: string(c), Balance: starting}, nil
}

func ListAccounts(ctx context.Context, userID int64) ([]Account, error) {
	rows, err := db.From(ctx).QueryContext(ctx, `SELECT id, name, type, currency, closed FROM accounts WHERE user_id = ? ORDER BY id`, userID)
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
		out[i].Balance, err = accountBalance(ctx, userID, out[i].ID)
		if err != nil {
			return nil, err
		}
	}
	if out == nil {
		out = []Account{}
	}
	return out, nil
}

func accountBalance(ctx context.Context, userID, accountID int64) (int64, error) {
	var n sql.NullInt64
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE user_id = ? AND account_id = ?`,
		userID, accountID,
	).Scan(&n)
	return n.Int64, err
}

func GetAccount(ctx context.Context, userID, id int64) (*Account, error) {
	var a Account
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT id, name, type, currency, closed FROM accounts WHERE id = ? AND user_id = ?`, id, userID,
	).Scan(&a.ID, &a.Name, &a.Type, &a.Currency, &a.Closed)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	a.Balance, err = accountBalance(ctx, userID, a.ID)
	return &a, err
}

func SetAccountClosed(ctx context.Context, userID, accountID int64, closed bool) (*Account, error) {
	a, err := GetAccount(ctx, userID, accountID)
	if err != nil {
		return nil, err
	}
	res, err := db.From(ctx).ExecContext(ctx,
		`UPDATE accounts SET closed = ? WHERE id = ? AND user_id = ?
		 AND (? = 0 OR (SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE user_id = ? AND account_id = ?) = 0)`,
		closed, accountID, userID, closed, userID, accountID,
	)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("only an account with a zero balance can be closed")
	}
	a.Closed = closed
	return a, nil
}

func HasData(ctx context.Context, userID int64) (bool, error) {
	var n int
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT (SELECT COUNT(*) FROM accounts WHERE user_id = ?) + (SELECT COUNT(*) FROM category_groups WHERE user_id = ?)`,
		userID, userID,
	).Scan(&n)
	return n > 0, err
}
