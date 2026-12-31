package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/db"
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

func prepareTransaction(ctx context.Context, budgetID int64, t *Transaction) (*Account, error) {
	acct, err := GetAccount(ctx, budgetID, t.AccountID)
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
		cat, err := GetCategory(ctx, budgetID, *t.CategoryID)
		if err != nil {
			return nil, err
		}
		if cat.Currency != t.Currency {
			return nil, fmt.Errorf("category currency must match account")
		}
	}
	return acct, nil
}

func AddTransaction(ctx context.Context, budgetID int64, t Transaction) (*Transaction, error) {
	if _, err := prepareTransaction(ctx, budgetID, &t); err != nil {
		return nil, err
	}
	res, err := db.From(ctx).ExecContext(ctx,
		`INSERT INTO transactions (budget_id, account_id, category_id, amount, currency, date, payee, memo, kind, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		budgetID, t.AccountID, t.CategoryID, t.Amount, t.Currency, t.Date, t.Payee, t.Memo, t.Kind, now(),
	)
	if err != nil {
		return nil, err
	}
	t.ID, _ = res.LastInsertId()
	return &t, nil
}

func GetTransaction(ctx context.Context, budgetID, id int64) (*Transaction, error) {
	var t Transaction
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT id, account_id, category_id, amount, currency, date, payee, memo, kind, transfer_id
		 FROM transactions WHERE id = ? AND budget_id = ?`, id, budgetID,
	).Scan(&t.ID, &t.AccountID, &t.CategoryID, &t.Amount, &t.Currency, &t.Date, &t.Payee, &t.Memo, &t.Kind, &t.TransferID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func editableTransaction(ctx context.Context, budgetID, id int64) (currency string, err error) {
	t, err := GetTransaction(ctx, budgetID, id)
	if err != nil {
		return "", err
	}
	if t.Kind != "inflow" && t.Kind != "outflow" {
		return "", fmt.Errorf("transfers and reconciliations can't be changed")
	}
	acct, err := GetAccount(ctx, budgetID, t.AccountID)
	if err != nil {
		return "", err
	}
	if acct.Closed {
		return "", fmt.Errorf("reopen the account to change its transactions")
	}
	return t.Currency, nil
}

func DeleteTransaction(ctx context.Context, budgetID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := editableTransaction(ctx, budgetID, id); err != nil {
			return err
		}
		_, err := db.From(ctx).ExecContext(ctx, `DELETE FROM transactions WHERE id = ? AND budget_id = ?`, id, budgetID)
		return err
	})
}

func UpdateTransaction(ctx context.Context, budgetID int64, t Transaction) (*Transaction, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*Transaction, error) {
		currency, err := editableTransaction(ctx, budgetID, t.ID)
		if err != nil {
			return nil, err
		}
		if _, err := time.Parse("2006-01-02", t.Date); err != nil {
			return nil, fmt.Errorf("date must be YYYY-MM-DD")
		}
		t.Currency = currency
		t.Kind = ""
		acct, err := prepareTransaction(ctx, budgetID, &t)
		if err != nil {
			return nil, err
		}
		if acct.Closed {
			return nil, fmt.Errorf("can't move a transaction into a closed account")
		}
		_, err = db.From(ctx).ExecContext(ctx,
			`UPDATE transactions SET account_id = ?, category_id = ?, amount = ?, date = ?, payee = ?, memo = ?, kind = ?
			 WHERE id = ? AND budget_id = ?`,
			t.AccountID, t.CategoryID, t.Amount, t.Date, t.Payee, t.Memo, t.Kind, t.ID, budgetID,
		)
		if err != nil {
			return nil, err
		}
		return &t, nil
	})
}

func ListTransactions(ctx context.Context, budgetID, accountID int64) ([]Transaction, error) {
	if _, err := GetAccount(ctx, budgetID, accountID); err != nil {
		return nil, err
	}
	return queryTransactions(ctx, `WHERE budget_id = ? AND account_id = ? ORDER BY date, id`, budgetID, accountID)
}

func CategoryActivity(ctx context.Context, budgetID, categoryID int64, month string) ([]Transaction, error) {
	return queryTransactions(ctx,
		`WHERE budget_id = ? AND category_id = ? AND date >= ? AND date <= ? ORDER BY date DESC, id DESC`,
		budgetID, categoryID, month+"-01", monthEnd(month),
	)
}

func queryTransactions(ctx context.Context, clauses string, args ...any) ([]Transaction, error) {
	rows, err := db.From(ctx).QueryContext(ctx,
		`SELECT id, account_id, category_id, amount, currency, date, payee, memo, kind, transfer_id FROM transactions `+clauses,
		args...,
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

func Transfer(ctx context.Context, budgetID, fromID, toID int64, amount int64, date, memo string) error {
	return TransferMemos(ctx, budgetID, fromID, toID, amount, date, memo, memo)
}

func TransferMemos(ctx context.Context, budgetID, fromID, toID int64, amount int64, date, fromMemo, toMemo string) error {
	if amount <= 0 {
		return fmt.Errorf("transfer amount must be positive")
	}
	from, err := GetAccount(ctx, budgetID, fromID)
	if err != nil {
		return err
	}
	to, err := GetAccount(ctx, budgetID, toID)
	if err != nil {
		return err
	}
	if from.Currency != to.Currency {
		return fmt.Errorf("transfer must be same currency")
	}
	if date == "" {
		date = time.Now().In(laPaz()).Format("2006-01-02")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		res, err := db.From(ctx).ExecContext(ctx,
			`INSERT INTO transactions (budget_id, account_id, category_id, amount, currency, date, payee, memo, kind, created_at)
			 VALUES (?, ?, NULL, ?, ?, ?, ?, ?, 'transfer', ?)`,
			budgetID, fromID, -amount, from.Currency, date, to.Name, fromMemo, now(),
		)
		if err != nil {
			return err
		}
		id1, _ := res.LastInsertId()
		res, err = db.From(ctx).ExecContext(ctx,
			`INSERT INTO transactions (budget_id, account_id, category_id, amount, currency, date, payee, memo, kind, transfer_id, created_at)
			 VALUES (?, ?, NULL, ?, ?, ?, ?, ?, 'transfer', ?, ?)`,
			budgetID, toID, amount, to.Currency, date, from.Name, toMemo, id1, now(),
		)
		if err != nil {
			return err
		}
		id2, _ := res.LastInsertId()
		_, err = db.From(ctx).ExecContext(ctx, `UPDATE transactions SET transfer_id = ? WHERE id = ? AND budget_id = ?`, id2, id1, budgetID)
		return err
	})
}

func Reconcile(ctx context.Context, budgetID, accountID int64, target int64, date string) error {
	acct, err := GetAccount(ctx, budgetID, accountID)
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
	_, err = db.From(ctx).ExecContext(ctx,
		`INSERT INTO transactions (budget_id, account_id, category_id, amount, currency, date, payee, memo, kind, created_at)
		 VALUES (?, ?, NULL, ?, ?, ?, '', 'Reconciliation', 'adjustment', ?)`,
		budgetID, accountID, diff, acct.Currency, date, now(),
	)
	return err
}
