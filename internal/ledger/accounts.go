package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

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

func CreateAccount(ctx context.Context, budgetID int64, name, typ, currency string, starting int64, date string) (*Account, error) {
	c, err := money.ParseCurrency(currency)
	if err != nil {
		return nil, err
	}
	if typ != "checking" && typ != "savings" && typ != "cash" {
		return nil, fmt.Errorf("account type must be checking, savings, or cash")
	}
	if date, err = dateOrToday(date); err != nil {
		return nil, err
	}
	var id int64
	err = db.Transaction(ctx, func(ctx context.Context) error {
		res, err := db.From(ctx).ExecContext(ctx,
			`INSERT INTO accounts (budget_id, name, type, currency, created_at) VALUES (?, ?, ?, ?, ?)`,
			budgetID, name, typ, string(c), now(),
		)
		if err != nil {
			return err
		}
		id, _ = res.LastInsertId()
		if starting == 0 {
			return nil
		}
		_, err = db.From(ctx).ExecContext(ctx,
			`INSERT INTO transactions (budget_id, account_id, category_id, amount, currency, date, payee, memo, kind, created_at)
			 VALUES (?, ?, NULL, ?, ?, ?, '', 'Starting balance', 'inflow', ?)`,
			budgetID, id, starting, string(c), date, now(),
		)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &Account{ID: id, Name: name, Type: typ, Currency: string(c), Balance: starting}, nil
}

func ListAccounts(ctx context.Context, budgetID int64) ([]Account, error) {
	rows, err := db.From(ctx).QueryContext(ctx, `SELECT id, name, type, currency, closed FROM accounts WHERE budget_id = ? ORDER BY id`, budgetID)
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
		out[i].Balance, err = accountBalance(ctx, budgetID, out[i].ID)
		if err != nil {
			return nil, err
		}
	}
	if out == nil {
		out = []Account{}
	}
	return out, nil
}

func accountBalance(ctx context.Context, budgetID, accountID int64) (int64, error) {
	var n sql.NullInt64
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE budget_id = ? AND account_id = ?`,
		budgetID, accountID,
	).Scan(&n)
	return n.Int64, err
}

func GetAccount(ctx context.Context, budgetID, id int64) (*Account, error) {
	var a Account
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT id, name, type, currency, closed FROM accounts WHERE id = ? AND budget_id = ?`, id, budgetID,
	).Scan(&a.ID, &a.Name, &a.Type, &a.Currency, &a.Closed)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	a.Balance, err = accountBalance(ctx, budgetID, a.ID)
	return &a, err
}

func openAccount(ctx context.Context, budgetID, id int64) (*Account, error) {
	a, err := GetAccount(ctx, budgetID, id)
	if err != nil {
		return nil, err
	}
	if a.Closed {
		return nil, fmt.Errorf("reopen %s to change its transactions", a.Name)
	}
	return a, nil
}

func SetAccountClosed(ctx context.Context, budgetID, accountID int64, closed bool) (*Account, error) {
	a, err := GetAccount(ctx, budgetID, accountID)
	if err != nil {
		return nil, err
	}
	res, err := db.From(ctx).ExecContext(ctx,
		`UPDATE accounts SET closed = ? WHERE id = ? AND budget_id = ?
		 AND (? = 0 OR (SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE budget_id = ? AND account_id = ?) = 0)`,
		closed, accountID, budgetID, closed, budgetID, accountID,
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

func HasData(ctx context.Context, budgetID int64) (bool, error) {
	var n int
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT (SELECT COUNT(*) FROM accounts WHERE budget_id = ?) + (SELECT COUNT(*) FROM category_groups WHERE budget_id = ?)`,
		budgetID, budgetID,
	).Scan(&n)
	return n > 0, err
}
