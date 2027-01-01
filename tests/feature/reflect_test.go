package feature_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"app/internal/ledger"
	"app/tests"
)

var midDecember = time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)

type reflectBook struct {
	t          *testing.T
	ctx        context.Context
	budget     int64
	account    *ledger.Account
	group      *ledger.Group
	categories map[string]*ledger.Category
}

func newReflectBook(t *testing.T, ctx context.Context, budget int64, currency, start string) *reflectBook {
	t.Helper()
	account, err := ledger.CreateAccount(ctx, budget, "Bank "+currency, "checking", currency, 100000, start)
	if err != nil {
		t.Fatal(err)
	}
	group, err := ledger.CreateGroup(ctx, budget, "Everyday "+currency)
	if err != nil {
		t.Fatal(err)
	}
	return &reflectBook{t: t, ctx: ctx, budget: budget, account: account, group: group, categories: map[string]*ledger.Category{}}
}

func (b *reflectBook) category(name string, target, dueDay int64) *ledger.Category {
	b.t.Helper()
	if c, ok := b.categories[name]; ok {
		return c
	}
	c, err := ledger.CreateCategory(b.ctx, b.budget, b.group.ID, name, b.account.Currency)
	if err != nil {
		b.t.Fatal(err)
	}
	if target > 0 {
		if _, err := ledger.UpdateCategory(b.ctx, b.budget, c.ID, ledger.CategoryEdit{GroupID: b.group.ID, Name: name, Target: target, DueDay: dueDay}); err != nil {
			b.t.Fatal(err)
		}
	}
	b.categories[name] = c
	return c
}

func (b *reflectBook) add(t ledger.Transaction) {
	b.t.Helper()
	t.AccountID = b.account.ID
	if _, err := ledger.AddTransaction(b.ctx, b.budget, t); err != nil {
		b.t.Fatal(err)
	}
}

func (b *reflectBook) buy(name, date string, amounts ...int64) {
	b.t.Helper()
	for _, amount := range amounts {
		b.add(ledger.Transaction{CategoryID: &b.category(name, 0, 0).ID, Amount: -amount, Date: date})
	}
}

func (b *reflectBook) reflect(currency, month string, now time.Time) *ledger.Reflection {
	b.t.Helper()
	r, err := ledger.Reflect(b.ctx, b.budget, currency, month, now)
	if err != nil {
		b.t.Fatal(err)
	}
	return r
}

func TestReflectCountsIncomeAndSpendingButNotCorrections(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	budget := budgetOf(t, ctx, member(t, ctx, "alice@example.com"))
	bob := newReflectBook(t, ctx, budget, "BOB", "2026-08-05")
	usd := newReflectBook(t, ctx, budget, "USD", "2026-08-05")
	food := bob.category("Food", 0, 0)
	cash, _ := ledger.CreateAccount(ctx, budget, "Cash", "cash", "BOB", 0, "2026-08-05")

	bob.add(ledger.Transaction{Amount: 200000, Date: "2026-11-30", Payee: "Salary"})
	bob.add(ledger.Transaction{Amount: 50000, Date: "2026-11-02", Payee: "Starting Balance"})
	bob.add(ledger.Transaction{Amount: -2000, Date: "2026-11-02", Payee: "Starting Balance", Kind: "adjustment"})
	bob.add(ledger.Transaction{Amount: 1000, Date: "2026-11-03", Payee: "Reconciliation Balance Adjustment"})
	bob.add(ledger.Transaction{Amount: -700, Date: "2026-11-04", Memo: "Reconciliation", Kind: "adjustment"})
	bob.buy("Food", "2026-11-05", 30000)
	bob.add(ledger.Transaction{CategoryID: &food.ID, Amount: 5000, Date: "2026-11-06", Payee: "Refund"})
	if err := ledger.Transfer(ctx, budget, bob.account.ID, cash.ID, 10000, "2026-11-07", ""); err != nil {
		t.Fatal(err)
	}
	usd.add(ledger.Transaction{Amount: 77700, Date: "2026-11-08"})
	usd.buy("Server", "2026-11-09", 555)

	got := bob.reflect("BOB", "2026-11", midDecember)
	november := got.Months[5]
	if november != (ledger.ReflectMonth{Month: "2026-11", HasData: true, MoneyIn: 200000, Spent: 25000}) {
		t.Fatalf("November = %+v", november)
	}
	if got.Starting != 48000 || got.Adjustments != 300 {
		t.Fatalf("starting = %d, adjustments = %d, want 48000 and 300", got.Starting, got.Adjustments)
	}
	accounts, _ := ledger.ListAccounts(ctx, budget)
	change := int64(-100000)
	for _, a := range accounts {
		if a.Currency == "BOB" {
			change += a.Balance
		}
	}
	if sum := november.MoneyIn - november.Spent + got.Starting + got.Adjustments; sum != change {
		t.Fatalf("the sum says accounts changed by %d, they changed by %d", sum, change)
	}
	if len(got.Groups) != 1 || got.Groups[0].Spent != 25000 || len(got.Groups[0].Categories) != 1 {
		t.Fatalf("groups = %+v", got.Groups)
	}

	detail, err := ledger.ReflectCategory(ctx, budget, food.ID, "2026-11", midDecember)
	if err != nil {
		t.Fatal(err)
	}
	if m := detail.Months[5]; m.Spent != 25000 || m.Purchases != 1 || m.Typical != 30000 || len(detail.Transactions) != 2 {
		t.Fatalf("detail = %+v, transactions = %+v", m, detail.Transactions)
	}
}

func TestReflectPointsStartExactlyAtTheirThreshold(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice := member(t, ctx, "alice@example.com")
	before := []string{"2026-08-10", "2026-09-10", "2026-10-10"}
	steady := func(b *reflectBook, name string, amount int64) {
		for _, date := range append(slices.Clone(before), "2026-11-10") {
			b.buy(name, date, amount)
		}
	}
	usual := func(b *reflectBook, name string, amount int64) {
		for _, date := range before {
			b.buy(name, date, amount)
		}
	}
	cases := []struct {
		name string
		book func(b *reflectBook)
		want []string
	}{
		{"a rise of 25%", func(b *reflectBook) { usual(b, "Food", 10000); b.buy("Food", "2026-11-10", 12500) }, []string{"rise Food 2500"}},
		{"a rise just under 25%", func(b *reflectBook) { usual(b, "Food", 10000); b.buy("Food", "2026-11-10", 12499) }, nil},
		{"a rise of 5% of the month", func(b *reflectBook) {
			usual(b, "Food", 10000)
			b.buy("Food", "2026-11-10", 12500)
			steady(b, "Rent", 37500)
		}, []string{"rise Food 2500"}},
		{"a rise just under 5% of the month", func(b *reflectBook) {
			usual(b, "Food", 10000)
			b.buy("Food", "2026-11-10", 12500)
			steady(b, "Rent", 37501)
		}, nil},
		{"one purchase of 60% of the rise", func(b *reflectBook) {
			usual(b, "Food", 10000)
			b.buy("Food", "2026-11-10", 2000, 2000, 2000, 2000, 2000, 1500, 2250)
		}, []string{"one_purchase Food 2250"}},
		{"one purchase just under 60% of the rise", func(b *reflectBook) {
			usual(b, "Food", 10000)
			b.buy("Food", "2026-11-10", 2000, 2000, 2000, 2000, 2000, 1500, 2249)
		}, []string{"rise Food 3749"}},
		{"the rest exactly 15% below usual", func(b *reflectBook) { usual(b, "Food", 10000); b.buy("Food", "2026-11-10", 4000, 4500, 9000) }, []string{"one_purchase Food 9000"}},
		{"the rest more than 15% below usual", func(b *reflectBook) { usual(b, "Food", 10000); b.buy("Food", "2026-11-10", 4000, 4499, 9000) }, []string{"rise Food 7499"}},
		{"only the two largest rises", func(b *reflectBook) {
			for n, name := range []string{"Small", "Large", "Medium"} {
				usual(b, name, 1000)
				b.buy(name, "2026-11-10", []int64{3000, 9000, 6000}[n])
			}
		}, []string{"rise Large 8000", "rise Medium 5000"}},
		{"a target passed by 20% three times", func(b *reflectBook) {
			b.category("Food", 10000, 0)
			b.buy("Food", "2026-08-10", 12000)
			b.buy("Food", "2026-09-10", 12000)
			b.buy("Food", "2026-10-10", 12000)
			b.buy("Food", "2026-11-10", 12000)
		}, []string{"target Food 10000"}},
		{"a target passed by 20% only twice", func(b *reflectBook) {
			b.category("Food", 10000, 0)
			b.buy("Food", "2026-08-10", 12000)
			b.buy("Food", "2026-09-10", 11999)
			b.buy("Food", "2026-10-10", 12000)
			b.buy("Food", "2026-11-10", 12000)
		}, nil},
		{"bills of 30%", func(b *reflectBook) {
			b.category("Loan", 3000, 5)
			b.add(ledger.Transaction{Amount: 10000, Date: "2026-11-01"})
			steady(b, "Loan", 3000)
		}, []string{"bills  30"}},
		{"bills just under 30%", func(b *reflectBook) {
			b.category("Loan", 3000, 5)
			b.add(ledger.Transaction{Amount: 10000, Date: "2026-11-01"})
			steady(b, "Loan", 2999)
		}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			budget, err := ledger.CreateBudget(ctx, alice.ID, "Case")
			if err != nil {
				t.Fatal(err)
			}
			b := newReflectBook(t, ctx, budget.ID, "BOB", "2026-07-01")
			tc.book(b)
			var got []string
			for _, p := range b.reflect("BOB", "2026-11", midDecember).Points {
				got = append(got, fmt.Sprintf("%s %s %d", p.Kind, p.Name, p.Amount+p.Percent))
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("points = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReflectComparesTheCurrentMonthThroughTheSameDay(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	b := newReflectBook(t, ctx, budgetOf(t, ctx, member(t, ctx, "alice@example.com")), "BOB", "2026-11-01")
	b.buy("Food", "2026-12-30", 1000)
	b.buy("Food", "2026-12-31", 100000)
	b.buy("Food", "2027-01-05", 2000)
	b.buy("Food", "2027-01-31", 50000)
	b.buy("Food", "2027-02-28", 3000)
	b.buy("Food", "2027-03-02", 700)
	b.buy("Food", "2027-03-31", 99900)
	lateOnMarch30 := time.Date(2027, 3, 31, 3, 30, 0, 0, time.UTC)

	got := b.reflect("BOB", "2027-03", lateOnMarch30)
	if got.Period.Today != "2027-03-30" || got.Months[5].Spent != 700 {
		t.Fatalf("today = %s, spent = %d, want 2027-03-30 and 700", got.Period.Today, got.Months[5].Spent)
	}
	if usual := got.Groups[0].Usual; usual == nil || *usual != 2000 {
		t.Fatalf("usual through day 30 = %v, want the median of 1000, 2000 and 3000", usual)
	}
	pace := got.Pace
	if pace == nil || len(pace.Spent) != 30 || len(pace.Usual) != 31 {
		t.Fatalf("pace = %+v", pace)
	}
	if pace.Spent[0] != 0 || pace.Spent[29] != 700 || pace.Usual[4] != 0 || pace.Usual[29] != 2000 || pace.Usual[30] != 52000 {
		t.Fatalf("pace = %+v", pace)
	}
	if len(got.Points) != 0 {
		t.Fatalf("an unfinished month has points: %+v", got.Points)
	}
	if month := b.reflect("BOB", "", lateOnMarch30).Period.Month; month != "2027-02" {
		t.Fatalf("opens on %s, want the last finished month", month)
	}
	if month := b.reflect("BOB", "2027-09", lateOnMarch30).Period.Month; month != "2027-03" {
		t.Fatalf("a future month opens %s, want the current one", month)
	}
}

func TestReflectWaitsForThreeWholeMonthsBeforeComparing(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	budget := budgetOf(t, ctx, member(t, ctx, "alice@example.com"))

	empty, err := ledger.Reflect(ctx, budget, "", "", midDecember)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Period.Currency != "BOB" || empty.Period.First != "" || empty.Period.Month != "2026-12" || len(empty.Groups) != 0 {
		t.Fatalf("an empty budget reflects %+v", empty)
	}

	b := newReflectBook(t, ctx, budget, "USD", "2026-08-20")
	b.category("Food", 1000, 0)
	for _, date := range []string{"2026-08-21", "2026-09-10", "2026-10-10", "2026-11-10"} {
		b.buy("Food", date, 5000)
	}
	got := b.reflect("", "", midDecember)
	if got.Period.Currency != "USD" || got.Period.Month != "2026-11" || got.Period.First != "2026-08" {
		t.Fatalf("period = %+v", got.Period)
	}
	if got.Comparable || got.Groups[0].Usual != nil {
		t.Fatal("November was compared with August, which has only its last days")
	}
	if got.Months[1].HasData || !got.Months[2].HasData {
		t.Fatalf("months = %+v, want data from August on", got.Months)
	}
	if !got.TargetsReady || len(got.Targets) != 1 || got.Targets[0].Typical != 5000 {
		t.Fatalf("targets = %+v, want Food from September to November", got.Targets)
	}
	if october := b.reflect("USD", "2026-10", midDecember); october.TargetsReady {
		t.Fatal("October's targets used August, which has only its last days")
	}
	if december := b.reflect("USD", "2026-12", midDecember); !december.Comparable || december.Pace == nil {
		t.Fatal("December has three whole months before it and no comparison")
	}
}

func TestReflectTargetsSkipWhatIsHiddenOrSavedForLater(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	b := newReflectBook(t, ctx, budgetOf(t, ctx, member(t, ctx, "alice@example.com")), "BOB", "2026-07-01")
	for _, name := range []string{"Close", "Above", "Below", "Yearly", "Old"} {
		b.category(name, 10000, 0)
	}
	for _, date := range []string{"2026-09-10", "2026-10-10", "2026-11-10"} {
		b.buy("Close", date, 11000)
		b.buy("Above", date, 11001)
		b.buy("Below", date, 5000)
		b.buy("Old", date, 50000)
	}
	b.buy("Yearly", "2026-11-11", 120000)
	if err := ledger.SetCategoryHidden(ctx, b.budget, b.categories["Old"].ID, true); err != nil {
		t.Fatal(err)
	}
	accounts, _ := ledger.ListAccounts(ctx, b.budget)
	b.add(ledger.Transaction{Amount: -accounts[0].Balance, Date: "2026-11-30", Kind: "adjustment"})
	if _, err := ledger.SetAccountClosed(ctx, b.budget, b.account.ID, true); err != nil {
		t.Fatal(err)
	}

	got := b.reflect("BOB", "2026-11", midDecember)
	var names []string
	for _, target := range got.Targets {
		names = append(names, target.Name)
	}
	if !slices.Equal(names, []string{"Below", "Above"}) || got.TargetsClose != 1 {
		t.Fatalf("targets = %v and %d close, want Below, Above and 1", names, got.TargetsClose)
	}
	if spent := got.Months[5].Spent; spent != 197001 {
		t.Fatalf("spent = %d, want 197001 with the hidden category and the closed account", spent)
	}
}

func TestReflectPagesStayInsideTheBudget(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice, bob := member(t, ctx, "alice@example.com"), member(t, ctx, "bob@example.com")
	b := newReflectBook(t, ctx, budgetOf(t, ctx, alice), "BOB", "2026-09-01")
	b.buy("Food", "2026-11-10", 5000)
	detail := fmt.Sprintf("/reflect/categories/%d?month=2026-11", b.categories["Food"].ID)

	client.ActingAs(alice).Get("/reflect?month=2026-11").AssertOK().
		AssertProp("month", "2026-11").
		AssertProp("period.currency", "BOB").
		AssertProp("reflection.months.5.spent", 5000)
	client.ActingAs(alice).Get(detail).AssertOK().AssertProp("month", "2026-11").AssertProp("category.months.5.spent", 5000)
	client.ActingAs(bob).Get("/reflect?month=2026-11").AssertOK().AssertProp("reflection.groups", []any{}).AssertProp("period.first", "")
	client.ActingAs(bob).Get(detail).AssertNotFound()
}
