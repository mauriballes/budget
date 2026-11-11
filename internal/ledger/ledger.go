package ledger

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mauriballes/budget/internal/money"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

type Store struct {
	DB *sql.DB
}

type Account struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Currency string `json:"currency"`
	Balance  int64  `json:"balance"`
}

type Group struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Categories []Category `json:"categories"`
}

type Category struct {
	ID        int64  `json:"id"`
	GroupID   int64  `json:"group_id"`
	Name      string `json:"name"`
	Currency  string `json:"currency"`
	Assigned  int64  `json:"assigned"`
	Activity  int64  `json:"activity"`
	Available int64  `json:"available"`
}

type Transaction struct {
	ID         int64   `json:"id"`
	AccountID  int64   `json:"account_id"`
	CategoryID *int64  `json:"category_id"`
	Amount     int64   `json:"amount"`
	Currency   string  `json:"currency"`
	Date       string  `json:"date"`
	Payee      string  `json:"payee"`
	Memo       string  `json:"memo"`
	Kind       string  `json:"kind"`
	TransferID *int64  `json:"transfer_id,omitempty"`
}

type Draft struct {
	ID                   int64   `json:"id"`
	RawText              string  `json:"raw_text"`
	Amount               *int64  `json:"amount"`
	Currency             *string `json:"currency"`
	AccountID            *int64  `json:"account_id"`
	SuggestedCategoryID  *int64  `json:"suggested_category_id"`
	ParseError           *string `json:"parse_error"`
	Status               string  `json:"status"`
	CreatedAt            string  `json:"created_at"`
}

type Plan struct {
	Month         string           `json:"month"`
	ReadyToAssign []money.Balance  `json:"ready_to_assign"`
	Groups        []Group          `json:"groups"`
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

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
	rows, err := s.DB.Query(`SELECT id, name, type, currency FROM accounts WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Account
	for rows.Next() {
		var a Account
		if err := rows.Scan(&a.ID, &a.Name, &a.Type, &a.Currency); err != nil {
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
		`SELECT id, name, type, currency FROM accounts WHERE id = ? AND user_id = ?`, id, userID,
	).Scan(&a.ID, &a.Name, &a.Type, &a.Currency)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	a.Balance, err = s.accountBalance(userID, a.ID)
	return &a, err
}

func (s *Store) CreateGroup(userID int64, name string) (*Group, error) {
	res, err := s.DB.Exec(`INSERT INTO category_groups (user_id, name, sort) VALUES (?, ?, 0)`, userID, name)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Group{ID: id, Name: name, Categories: []Category{}}, nil
}

func (s *Store) CreateCategory(userID, groupID int64, name, currency string) (*Category, error) {
	c, err := money.ParseCurrency(currency)
	if err != nil {
		return nil, err
	}
	var gid int64
	err = s.DB.QueryRow(`SELECT id FROM category_groups WHERE id = ? AND user_id = ?`, groupID, userID).Scan(&gid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	res, err := s.DB.Exec(
		`INSERT INTO categories (user_id, group_id, name, currency, sort) VALUES (?, ?, ?, ?, 0)`,
		userID, groupID, name, string(c),
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Category{ID: id, GroupID: groupID, Name: name, Currency: string(c)}, nil
}

func (s *Store) GetCategory(userID, id int64) (*Category, error) {
	var c Category
	err := s.DB.QueryRow(
		`SELECT id, group_id, name, currency FROM categories WHERE id = ? AND user_id = ?`, id, userID,
	).Scan(&c.ID, &c.GroupID, &c.Name, &c.Currency)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (s *Store) ListCategories(userID int64) ([]Category, error) {
	rows, err := s.DB.Query(`SELECT id, group_id, name, currency FROM categories WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.GroupID, &c.Name, &c.Currency); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if out == nil {
		out = []Category{}
	}
	return out, rows.Err()
}

func (s *Store) Assign(userID, categoryID int64, month string, amount int64) error {
	if !validMonth(month) {
		return fmt.Errorf("month must be YYYY-MM")
	}
	if _, err := s.GetCategory(userID, categoryID); err != nil {
		return err
	}
	_, err := s.DB.Exec(
		`INSERT INTO assignments (user_id, category_id, month, amount, created_at) VALUES (?, ?, ?, ?, ?)`,
		userID, categoryID, month, amount, now(),
	)
	return err
}

func (s *Store) Cover(userID, fromID, toID int64, month string, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("cover amount must be positive")
	}
	from, err := s.GetCategory(userID, fromID)
	if err != nil {
		return err
	}
	to, err := s.GetCategory(userID, toID)
	if err != nil {
		return err
	}
	if from.Currency != to.Currency {
		return fmt.Errorf("cover must be same currency")
	}
	if err := s.Assign(userID, fromID, month, -amount); err != nil {
		return err
	}
	return s.Assign(userID, toID, month, amount)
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
	res, err := s.DB.Exec(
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
	rows, err := s.DB.Query(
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
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(
		`INSERT INTO transactions (user_id, account_id, category_id, amount, currency, date, payee, memo, kind, created_at)
		 VALUES (?, ?, NULL, ?, ?, ?, ?, ?, 'transfer', ?)`,
		userID, fromID, -amount, from.Currency, date, to.Name, memo, now(),
	)
	if err != nil {
		return err
	}
	id1, _ := res.LastInsertId()
	res, err = tx.Exec(
		`INSERT INTO transactions (user_id, account_id, category_id, amount, currency, date, payee, memo, kind, transfer_id, created_at)
		 VALUES (?, ?, NULL, ?, ?, ?, ?, ?, 'transfer', ?, ?)`,
		userID, toID, amount, to.Currency, date, from.Name, memo, id1, now(),
	)
	if err != nil {
		return err
	}
	id2, _ := res.LastInsertId()
	if _, err := tx.Exec(`UPDATE transactions SET transfer_id = ? WHERE id = ? AND user_id = ?`, id2, id1, userID); err != nil {
		return err
	}
	return tx.Commit()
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
	_, err = s.DB.Exec(
		`INSERT INTO transactions (user_id, account_id, category_id, amount, currency, date, payee, memo, kind, created_at)
		 VALUES (?, ?, NULL, ?, ?, ?, '', 'Reconciliation', 'adjustment', ?)`,
		userID, accountID, diff, acct.Currency, date, now(),
	)
	return err
}

func (s *Store) InsertDraft(userID int64, raw string, amount *int64, currency *string, accountID, suggested *int64, parseErr *string) (*Draft, error) {
	if accountID != nil {
		if _, err := s.GetAccount(userID, *accountID); err != nil {
			return nil, err
		}
	}
	nows := now()
	res, err := s.DB.Exec(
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
	err := s.DB.QueryRow(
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
	rows, err := s.DB.Query(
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
	res, err := s.DB.Exec(`DELETE FROM drafts WHERE id = ? AND user_id = ? AND status = 'pending'`, id, userID)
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
	if _, err := s.DB.Exec(`UPDATE drafts SET status = 'posted' WHERE id = ? AND user_id = ?`, draftID, userID); err != nil {
		return nil, err
	}
	if _, err := s.DB.Exec(`UPDATE transactions SET draft_id = ? WHERE id = ? AND user_id = ?`, draftID, t.ID, userID); err != nil {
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
			res.CoverCandidates = append(res.CoverCandidates, c)
		}
	}
	return res, nil
}

func (s *Store) Plan(userID int64, month string) (*Plan, error) {
	if !validMonth(month) {
		return nil, fmt.Errorf("month must be YYYY-MM")
	}
	groups, err := s.groups(userID)
	if err != nil {
		return nil, err
	}
	rta := map[string]int64{"BOB": 0, "USD": 0}
	if err := s.rtaInto(userID, rta); err != nil {
		return nil, err
	}
	for gi := range groups {
		for ci := range groups[gi].Categories {
			c := &groups[gi].Categories[ci]
			c.Assigned, err = s.assignedInMonth(userID, c.ID, month)
			if err != nil {
				return nil, err
			}
			c.Activity, err = s.activityInMonth(userID, c.ID, month)
			if err != nil {
				return nil, err
			}
			c.Available, err = s.categoryAvailable(userID, c.ID, month)
			if err != nil {
				return nil, err
			}
		}
	}
	plan := &Plan{
		Month: month,
		ReadyToAssign: []money.Balance{
			{Currency: "BOB", Amount: rta["BOB"]},
			{Currency: "USD", Amount: rta["USD"]},
		},
		Groups: groups,
	}
	return plan, nil
}

func (s *Store) groups(userID int64) ([]Group, error) {
	rows, err := s.DB.Query(`SELECT id, name FROM category_groups WHERE user_id = ? ORDER BY sort, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var groups []Group
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		g.Categories = []Category{}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	cats, err := s.ListCategories(userID)
	if err != nil {
		return nil, err
	}
	byID := map[int64]*Group{}
	for i := range groups {
		byID[groups[i].ID] = &groups[i]
	}
	for _, c := range cats {
		if g, ok := byID[c.GroupID]; ok {
			g.Categories = append(g.Categories, c)
		}
	}
	if groups == nil {
		groups = []Group{}
	}
	return groups, nil
}

func (s *Store) rtaInto(userID int64, rta map[string]int64) error {
	rows, err := s.DB.Query(
		`SELECT currency, COALESCE(SUM(amount), 0) FROM transactions
		 WHERE user_id = ? AND category_id IS NULL AND kind != 'transfer'
		 GROUP BY currency`, userID,
	)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cur string
		var n int64
		if err := rows.Scan(&cur, &n); err != nil {
			return err
		}
		rta[cur] += n
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows2, err := s.DB.Query(
		`SELECT c.currency, COALESCE(SUM(a.amount), 0)
		 FROM assignments a JOIN categories c ON c.id = a.category_id
		 WHERE a.user_id = ? GROUP BY c.currency`, userID,
	)
	if err != nil {
		return err
	}
	defer rows2.Close()
	for rows2.Next() {
		var cur string
		var n int64
		if err := rows2.Scan(&cur, &n); err != nil {
			return err
		}
		rta[cur] -= n
	}
	return rows2.Err()
}

func (s *Store) assignedInMonth(userID, categoryID int64, month string) (int64, error) {
	var n sql.NullInt64
	err := s.DB.QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM assignments WHERE user_id = ? AND category_id = ? AND month = ?`,
		userID, categoryID, month,
	).Scan(&n)
	return n.Int64, err
}

func (s *Store) activityInMonth(userID, categoryID int64, month string) (int64, error) {
	var n sql.NullInt64
	err := s.DB.QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM transactions
		 WHERE user_id = ? AND category_id = ? AND date >= ? AND date <= ?`,
		userID, categoryID, month+"-01", monthEnd(month),
	).Scan(&n)
	return n.Int64, err
}

func (s *Store) categoryAvailable(userID, categoryID int64, month string) (int64, error) {
	end := monthEnd(month)
	var assigned, activity sql.NullInt64
	if err := s.DB.QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM assignments WHERE user_id = ? AND category_id = ? AND month <= ?`,
		userID, categoryID, month,
	).Scan(&assigned); err != nil {
		return 0, err
	}
	if err := s.DB.QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE user_id = ? AND category_id = ? AND date <= ?`,
		userID, categoryID, end,
	).Scan(&activity); err != nil {
		return 0, err
	}
	return assigned.Int64 + activity.Int64, nil
}

func laPaz() *time.Location {
	loc, err := time.LoadLocation("America/La_Paz")
	if err != nil {
		return time.FixedZone("America/La_Paz", -4*3600)
	}
	return loc
}

func validMonth(m string) bool {
	_, err := time.Parse("2006-01", m)
	return err == nil && len(m) == 7
}

func monthEnd(m string) string {
	t, err := time.Parse("2006-01", m)
	if err != nil {
		return m + "-28"
	}
	next := t.AddDate(0, 1, 0)
	last := next.AddDate(0, 0, -1)
	return last.Format("2006-01-02")
}
