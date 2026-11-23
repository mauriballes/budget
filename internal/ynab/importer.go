package ynab

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/mauriballes/budget/internal/ledger"
)

// ErrMismatch means the imported numbers did not match YNAB; nothing was written.
var ErrMismatch = errors.New("imported numbers do not match YNAB")

var errDryRun = errors.New("dry run")

// Report says what an import did, per currency, and every number that
// differs from YNAB. Committed is false after a dry run or any failure.
type Report struct {
	Counts      map[string]map[string]int
	Differences []string
	Committed   bool
}

// Import writes plans (at most one per currency, BOB or USD) into an empty
// user's ledger in one transaction, then compares account balances, every
// category's available in every YNAB month up to the current one, and Ready
// to Assign with YNAB.
// Any difference, error, or dryRun rolls everything back. now decides which
// months are finished, in America/La_Paz.
func Import(st *ledger.Store, userID int64, plans []*Plan, now time.Time, dryRun bool) (*Report, error) {
	seen := map[string]bool{}
	for _, p := range plans {
		cur := p.CurrencyFormat.ISOCode
		if cur != "BOB" && cur != "USD" {
			return nil, fmt.Errorf("plan %q is in %s; only BOB and USD are supported", p.Name, cur)
		}
		if seen[cur] {
			return nil, fmt.Errorf("two plans in %s; import at most one per currency", cur)
		}
		seen[cur] = true
	}
	loc, err := time.LoadLocation("America/La_Paz")
	if err != nil {
		loc = time.FixedZone("America/La_Paz", -4*3600)
	}
	current := now.In(loc).Format("2006-01")
	rep := &Report{Counts: map[string]map[string]int{}}
	err = st.InTx(func(st *ledger.Store) error {
		has, err := st.HasData(userID)
		if err != nil {
			return err
		}
		if has {
			return fmt.Errorf("this user already has accounts or categories; import only into an empty plan")
		}
		for _, p := range plans {
			im := &planImport{st: st, userID: userID, p: p, cur: p.CurrencyFormat.ISOCode, current: current, counts: map[string]int{}}
			if err := im.run(); err != nil {
				return fmt.Errorf("plan %q: %w", p.Name, err)
			}
			rep.Counts[im.cur] = im.counts
			diffs, err := im.check()
			if err != nil {
				return err
			}
			rep.Differences = append(rep.Differences, diffs...)
		}
		if len(rep.Differences) > 0 {
			return ErrMismatch
		}
		if dryRun {
			return errDryRun
		}
		return nil
	})
	switch {
	case errors.Is(err, errDryRun):
		return rep, nil
	case err != nil:
		return rep, err
	}
	rep.Committed = true
	return rep, nil
}

type planImport struct {
	st      *ledger.Store
	userID  int64
	p       *Plan
	cur     string
	current string
	counts  map[string]int

	accounts  map[string]int64 // YNAB account id -> ours, on-budget only
	offBudget map[string]bool
	cats      map[string]int64 // YNAB category id -> ours
	rta       string           // YNAB "Inflow: Ready to Assign" category id
}

// minor turns milliunits into minor units (cents, centavos).
func minor(milli int64) (int64, error) {
	if milli%10 != 0 {
		return 0, fmt.Errorf("amount %d milliunits is not a whole cent", milli)
	}
	return milli / 10, nil
}

func (im *planImport) run() error {
	for _, s := range im.p.Subtransactions {
		if !s.Deleted {
			return fmt.Errorf("split transactions are not supported")
		}
	}
	if err := im.importAccounts(); err != nil {
		return err
	}
	if err := im.importCategories(); err != nil {
		return err
	}
	if err := im.importTransactions(); err != nil {
		return err
	}
	if err := im.importAssignments(); err != nil {
		return err
	}
	// Close accounts last: closing needs a zero balance.
	for _, a := range im.p.Accounts {
		if a.Deleted || !a.OnBudget || !a.Closed {
			continue
		}
		if _, err := im.st.SetAccountClosed(im.userID, im.accounts[a.ID], true); err != nil {
			return fmt.Errorf("closing %q: %w", a.Name, err)
		}
	}
	return nil
}

func (im *planImport) importAccounts() error {
	im.accounts, im.offBudget = map[string]int64{}, map[string]bool{}
	for _, a := range im.p.Accounts {
		if a.Deleted {
			continue
		}
		if !a.OnBudget {
			im.offBudget[a.ID] = true
			im.counts["skipped off-budget accounts"]++
			continue
		}
		if a.Type != "checking" && a.Type != "savings" && a.Type != "cash" {
			return fmt.Errorf("account %q has type %s; only checking, savings, and cash are supported", a.Name, a.Type)
		}
		na, err := im.st.CreateAccount(im.userID, a.Name, a.Type, im.cur, 0, "")
		if err != nil {
			return err
		}
		im.accounts[a.ID] = na.ID
		im.counts["accounts"]++
	}
	return nil
}

func (im *planImport) importCategories() error {
	groups := map[string]int64{}
	hiddenGroup := map[string]bool{}
	internal := map[string]bool{}
	for _, g := range im.p.CategoryGroups {
		if g.Deleted {
			continue
		}
		// YNAB's own groups; credit card accounts are refused in importAccounts.
		if g.Name == "Internal Master Category" || g.Name == "Credit Card Payments" {
			internal[g.ID] = true
			continue
		}
		ng, err := im.st.CreateGroup(im.userID, g.Name)
		if err != nil {
			return err
		}
		groups[g.ID] = ng.ID
		hiddenGroup[g.ID] = g.Hidden
	}
	im.cats = map[string]int64{}
	for _, c := range im.p.Categories {
		if c.Deleted {
			continue
		}
		if internal[c.CategoryGroupID] {
			if c.Name == "Inflow: Ready to Assign" {
				im.rta = c.ID
			}
			continue
		}
		gid, ok := groups[c.CategoryGroupID]
		if !ok {
			return fmt.Errorf("category %q is in an unknown group", c.Name)
		}
		nc, err := im.st.CreateCategory(im.userID, gid, c.Name, im.cur)
		if err != nil {
			return err
		}
		if c.Hidden || hiddenGroup[c.CategoryGroupID] {
			if err := im.st.SetCategoryHidden(im.userID, nc.ID, true); err != nil {
				return err
			}
		}
		im.cats[c.ID] = nc.ID
		im.counts["categories"]++
	}
	return nil
}

func (im *planImport) importTransactions() error {
	payees := map[string]string{}
	for _, p := range im.p.Payees {
		payees[p.ID] = p.Name
	}
	transferDone := map[string]bool{}
	memos := map[string]string{}
	for _, t := range im.p.Transactions {
		if t.Memo != nil {
			memos[t.ID] = *t.Memo
		}
	}
	for _, t := range im.p.Transactions {
		if t.Deleted {
			continue
		}
		if im.offBudget[t.AccountID] {
			im.counts["skipped off-budget transactions"]++
			continue
		}
		amt, err := minor(t.Amount)
		if err != nil {
			return err
		}
		memo := ""
		if t.Memo != nil {
			memo = *t.Memo
		}
		// Both accounts on budget: one Transfer for YNAB's two rows.
		if t.TransferAccountID != nil && !im.offBudget[*t.TransferAccountID] {
			if transferDone[t.ID] {
				continue
			}
			if t.TransferTransactionID != nil {
				transferDone[*t.TransferTransactionID] = true
			}
			// Each YNAB row keeps its own memo on its own side.
			from, to := im.accounts[t.AccountID], im.accounts[*t.TransferAccountID]
			fromMemo, toMemo := memo, ""
			if t.TransferTransactionID != nil {
				toMemo = memos[*t.TransferTransactionID]
			}
			if amt > 0 {
				from, to, fromMemo, toMemo = to, from, toMemo, fromMemo
			} else {
				amt = -amt
			}
			if err := im.st.TransferMemos(im.userID, from, to, amt, t.Date, fromMemo, toMemo); err != nil {
				return fmt.Errorf("transfer on %s: %w", t.Date, err)
			}
			im.counts["transfers"]++
			continue
		}
		// Everything else, including a transfer to an off-budget account,
		// is a plain transaction on this account.
		lt := ledger.Transaction{AccountID: im.accounts[t.AccountID], Amount: amt, Currency: im.cur, Date: t.Date, Memo: memo}
		if t.PayeeID != nil {
			lt.Payee = payees[*t.PayeeID]
		}
		if t.CategoryID == nil || *t.CategoryID == im.rta {
			if amt < 0 {
				lt.Kind = "adjustment" // money taken straight out of Ready to Assign
			}
			im.counts["to Ready to Assign"]++
		} else {
			id, ok := im.cats[*t.CategoryID]
			if !ok {
				return fmt.Errorf("transaction on %s has an unknown category", t.Date)
			}
			lt.CategoryID = &id
			im.counts["categorized"]++
		}
		if _, err := im.st.AddTransaction(im.userID, lt); err != nil {
			return fmt.Errorf("transaction on %s: %w", t.Date, err)
		}
	}
	return nil
}

// importAssignments copies YNAB's budgeted amounts. YNAB also resets an
// overspent category to zero the next month and takes the overspend out of
// Ready to Assign; here an overspend stays until covered, so a finished
// month's overspend becomes an assignment in the month after it.
func (im *planImport) importAssignments() error {
	for _, m := range im.p.Months {
		month := m.Month[:7]
		for _, c := range m.Categories {
			id, ok := im.cats[c.ID]
			if !ok || c.Deleted {
				continue
			}
			if c.Budgeted != 0 {
				amt, err := minor(c.Budgeted)
				if err != nil {
					return err
				}
				if err := im.st.Assign(im.userID, id, month, amt); err != nil {
					return err
				}
				im.counts["assignments"]++
			}
			if c.Balance < 0 && month < im.current {
				amt, err := minor(-c.Balance)
				if err != nil {
					return err
				}
				if err := im.st.Assign(im.userID, id, nextMonth(month), amt); err != nil {
					return err
				}
				im.counts["overspend catch-ups"]++
			}
		}
	}
	return nil
}

func nextMonth(m string) string {
	t, _ := time.Parse("2006-01", m)
	return t.AddDate(0, 1, 0).Format("2006-01")
}

// check compares the ledger with YNAB and returns each difference.
func (im *planImport) check() ([]string, error) {
	var diffs []string
	for _, a := range im.p.Accounts {
		if a.Deleted || !a.OnBudget {
			continue
		}
		got, err := im.st.GetAccount(im.userID, im.accounts[a.ID])
		if err != nil {
			return nil, err
		}
		want, err := minor(a.Balance)
		if err != nil {
			return nil, err
		}
		if got.Balance != want {
			diffs = append(diffs, fmt.Sprintf("%s account %q: YNAB %d, here %d", im.cur, a.Name, want, got.Balance))
		}
	}
	months := append([]Month(nil), im.p.Months...)
	sort.Slice(months, func(i, j int) bool { return months[i].Month < months[j].Month })
	var latest *Month
	for i, m := range months {
		month := m.Month[:7]
		if month > im.current {
			// YNAB already shows future months with this month's overspends
			// reset; here they stay red until covered, so those months differ.
			break
		}
		latest = &months[i]
		plan, err := im.st.Plan(im.userID, month)
		if err != nil {
			return nil, err
		}
		avail := map[int64]int64{}
		for _, g := range plan.Groups {
			for _, c := range g.Categories {
				avail[c.ID] = c.Available
			}
		}
		for _, c := range m.Categories {
			id, ok := im.cats[c.ID]
			if !ok || c.Deleted {
				continue
			}
			want, err := minor(c.Balance)
			if err != nil {
				return nil, err
			}
			if avail[id] != want {
				diffs = append(diffs, fmt.Sprintf("%s %s %q available: YNAB %d, here %d", im.cur, month, c.Name, want, avail[id]))
			}
		}
	}
	// Without YNAB's current month there is nothing to check Ready to Assign
	// against, and an incomplete response must not import.
	if latest == nil || latest.Month[:7] != im.current {
		return nil, fmt.Errorf("YNAB sent no data for %s; refusing an incomplete plan", im.current)
	}
	{
		plan, err := im.st.Plan(im.userID, im.current)
		if err != nil {
			return nil, err
		}
		want, err := minor(latest.ToBeBudgeted)
		if err != nil {
			return nil, err
		}
		for _, b := range plan.ReadyToAssign {
			if b.Currency == im.cur && b.Amount != want {
				diffs = append(diffs, fmt.Sprintf("%s Ready to Assign: YNAB %d, here %d", im.cur, want, b.Amount))
			}
		}
	}
	return diffs, nil
}
