package ledger

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
)

const reflectMonths = 6

type ReflectPeriod struct {
	Currency string `json:"currency"`
	Month    string `json:"month"`
	First    string `json:"first"`
	Current  string `json:"current"`
	Today    string `json:"today"`
}

type Reflection struct {
	Period       ReflectPeriod   `json:"period"`
	Comparable   bool            `json:"comparable"`
	Months       []ReflectMonth  `json:"months"`
	Starting     int64           `json:"starting"`
	Adjustments  int64           `json:"adjustments"`
	Groups       []ReflectGroup  `json:"groups"`
	Points       []ReflectPoint  `json:"points"`
	Pace         *ReflectPace    `json:"pace"`
	TargetsReady bool            `json:"targets_ready"`
	Targets      []ReflectTarget `json:"targets"`
	TargetsClose int             `json:"targets_close"`
}

type ReflectMonth struct {
	Month   string `json:"month"`
	HasData bool   `json:"has_data"`
	MoneyIn int64  `json:"money_in"`
	Spent   int64  `json:"spent"`
}

type ReflectSpending struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Spent int64  `json:"spent"`
	Usual *int64 `json:"usual"`
}

type ReflectGroup struct {
	ReflectSpending
	Categories []ReflectSpending `json:"categories"`
}

type ReflectPace struct {
	Spent []int64 `json:"spent"`
	Usual []int64 `json:"usual"`
}

type ReflectTarget struct {
	CategoryID int64  `json:"category_id"`
	Name       string `json:"name"`
	Target     int64  `json:"target"`
	Typical    int64  `json:"typical"`
}

type CategoryReflection struct {
	Period       ReflectPeriod          `json:"period"`
	ID           int64                  `json:"id"`
	Name         string                 `json:"name"`
	Target       int64                  `json:"target"`
	Usual        *int64                 `json:"usual"`
	Months       []CategoryReflectMonth `json:"months"`
	Transactions []Transaction          `json:"transactions"`
}

type CategoryReflectMonth struct {
	Month     string `json:"month"`
	HasData   bool   `json:"has_data"`
	Spent     int64  `json:"spent"`
	Purchases int    `json:"purchases"`
	Typical   int64  `json:"typical"`
}

type reflectHistory struct {
	ReflectPeriod
	transactions []Transaction
}

type transactionFilter func(Transaction) bool

func Reflect(ctx context.Context, budgetID int64, currency, month string, now time.Time) (*Reflection, error) {
	h, err := readReflectHistory(ctx, budgetID, currency, month, now)
	if err != nil {
		return nil, err
	}
	all, err := groups(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	out := &Reflection{Period: h.ReflectPeriod, Comparable: h.comparable(), Months: []ReflectMonth{}, Groups: []ReflectGroup{}, Points: []ReflectPoint{}, Targets: []ReflectTarget{}}
	for _, m := range h.months() {
		out.Months = append(out.Months, ReflectMonth{Month: m, HasData: h.hasData(m), MoneyIn: h.total(m, isMoneyIn), Spent: h.spent(m, isCategorized)})
	}
	out.Starting = h.total(h.Month, isStartingBalance)
	out.Adjustments = h.total(h.Month, isAdjustment)

	var categories []Category
	for _, g := range all {
		group := ReflectGroup{Categories: []ReflectSpending{}}
		ids := map[int64]bool{}
		for _, c := range g.Categories {
			if c.Currency != h.Currency {
				continue
			}
			categories = append(categories, c)
			ids[c.ID] = true
			if row, ok := h.spending(c.ID, c.Name, inCategory(c.ID)); ok {
				group.Categories = append(group.Categories, row)
			}
		}
		if len(group.Categories) == 0 {
			continue
		}
		group.ReflectSpending, _ = h.spending(g.ID, g.Name, func(t Transaction) bool { return t.CategoryID != nil && ids[*t.CategoryID] })
		slices.SortStableFunc(group.Categories, func(a, b ReflectSpending) int { return compareDescending(a.Spent, b.Spent) })
		out.Groups = append(out.Groups, group)
	}
	slices.SortStableFunc(out.Groups, func(a, b ReflectGroup) int { return compareDescending(a.Spent, b.Spent) })

	if h.inProgress() {
		out.Pace = h.pace()
	} else {
		out.Points = h.points(categories)
	}
	out.TargetsReady = h.targetsReady()
	out.Targets, out.TargetsClose = h.targets(categories)
	return out, nil
}

func ReflectCategory(ctx context.Context, budgetID, categoryID int64, month string, now time.Time) (*CategoryReflection, error) {
	c, err := GetCategory(ctx, budgetID, categoryID)
	if err != nil {
		return nil, err
	}
	h, err := readReflectHistory(ctx, budgetID, c.Currency, month, now)
	if err != nil {
		return nil, err
	}
	mine := inCategory(c.ID)
	out := &CategoryReflection{
		Period: h.ReflectPeriod, ID: c.ID, Name: c.Name, Target: c.Target, Usual: h.usual(mine),
		Months: []CategoryReflectMonth{}, Transactions: h.in(h.Month, mine),
	}
	for _, m := range h.months() {
		sizes := h.purchases(m, mine)
		out.Months = append(out.Months, CategoryReflectMonth{Month: m, HasData: h.hasData(m), Spent: h.spent(m, mine), Purchases: len(sizes), Typical: median(sizes)})
	}
	return out, nil
}

func readReflectHistory(ctx context.Context, budgetID int64, currency, month string, now time.Time) (*reflectHistory, error) {
	period, err := reflectPeriod(ctx, budgetID, currency, month, now)
	if err != nil {
		return nil, err
	}
	transactions, err := queryTransactions(ctx,
		`WHERE budget_id = ? AND currency = ? AND kind != 'transfer' AND date >= ? AND date <= ? ORDER BY date DESC, id DESC`,
		budgetID, period.Currency, addMonths(period.Month, 1-reflectMonths)+"-01", min(monthEnd(period.Month), period.Today))
	return &reflectHistory{ReflectPeriod: period, transactions: transactions}, err
}

func reflectPeriod(ctx context.Context, budgetID int64, currency, month string, now time.Time) (ReflectPeriod, error) {
	choices := []string{currency}
	if currency == "" {
		choices = []string{"BOB", "USD"}
	}
	today := now.In(laPaz()).Format("2006-01-02")
	current := today[:7]
	for _, choice := range choices {
		var first, finished string
		err := db.From(ctx).QueryRowContext(ctx,
			`SELECT COALESCE(MIN(date), ''), COALESCE(MAX(CASE WHEN date < ? THEN date END), '')
			 FROM transactions WHERE budget_id = ? AND currency = ? AND kind != 'transfer' AND date <= ?`,
			current+"-01", budgetID, choice, today,
		).Scan(&first, &finished)
		if err != nil {
			return ReflectPeriod{}, err
		}
		if first == "" {
			continue
		}
		if !validMonth(month) {
			month = current
			if finished != "" {
				month = finished[:7]
			}
		}
		return ReflectPeriod{Currency: choice, Month: max(min(month, current), first[:7]), First: first[:7], Current: current, Today: today}, nil
	}
	return ReflectPeriod{Currency: choices[0], Month: current, Current: current, Today: today}, nil
}

func isCategorized(t Transaction) bool { return t.CategoryID != nil }

func isStartingBalance(t Transaction) bool {
	return t.CategoryID == nil && (strings.EqualFold(t.Memo, "Starting balance") || strings.EqualFold(t.Payee, "Starting balance"))
}

func isMoneyIn(t Transaction) bool {
	fromYNAB := strings.EqualFold(t.Payee, "Reconciliation Balance Adjustment") || strings.EqualFold(t.Payee, "Manual Balance Adjustment")
	return t.CategoryID == nil && t.Kind == "inflow" && t.Amount > 0 && !isStartingBalance(t) && !fromYNAB
}

func isAdjustment(t Transaction) bool {
	return t.CategoryID == nil && !isStartingBalance(t) && !isMoneyIn(t)
}

func inCategory(id int64) transactionFilter {
	return func(t Transaction) bool { return t.CategoryID != nil && *t.CategoryID == id }
}

func (h *reflectHistory) months() []string {
	var out []string
	for n := 1 - reflectMonths; n <= 0; n++ {
		out = append(out, addMonths(h.Month, n))
	}
	return out
}

func (h *reflectHistory) monthsBefore(month string) []string {
	return []string{addMonths(month, -1), addMonths(month, -2), addMonths(month, -3)}
}

func (h *reflectHistory) inProgress() bool { return h.Month == h.Current }

func (h *reflectHistory) hasData(month string) bool { return h.First != "" && month >= h.First }

func (h *reflectHistory) complete(month string) bool { return h.First != "" && month > h.First }

func (h *reflectHistory) comparable() bool { return h.complete(addMonths(h.Month, -3)) }

func (h *reflectHistory) in(month string, keep transactionFilter) []Transaction {
	out := []Transaction{}
	for _, t := range h.transactions {
		if t.Date[:7] == month && keep(t) {
			out = append(out, t)
		}
	}
	return out
}

func (h *reflectHistory) total(month string, keep transactionFilter) int64 {
	var sum int64
	for _, t := range h.in(month, keep) {
		sum += t.Amount
	}
	return sum
}

func (h *reflectHistory) spent(month string, keep transactionFilter) int64 {
	return -h.total(month, func(t Transaction) bool { return isCategorized(t) && keep(t) })
}

func (h *reflectHistory) spentThrough(month, day string, keep transactionFilter) int64 {
	return h.spent(month, func(t Transaction) bool { return t.Date[8:] <= day && keep(t) })
}

func (h *reflectHistory) purchases(month string, keep transactionFilter) []int64 {
	var out []int64
	for _, t := range h.in(month, keep) {
		if t.Amount < 0 {
			out = append(out, -t.Amount)
		}
	}
	return out
}

func (h *reflectHistory) usual(keep transactionFilter) *int64 {
	if !h.comparable() {
		return nil
	}
	day := "31"
	if h.inProgress() {
		day = h.Today[8:]
	}
	usual := h.usualThrough(day, keep)
	return &usual
}

func (h *reflectHistory) usualThrough(day string, keep transactionFilter) int64 {
	var before []int64
	for _, m := range h.monthsBefore(h.Month) {
		before = append(before, h.spentThrough(m, day, keep))
	}
	return median(before)
}

func (h *reflectHistory) spending(id int64, name string, keep transactionFilter) (ReflectSpending, bool) {
	row := ReflectSpending{ID: id, Name: name, Spent: h.spent(h.Month, keep), Usual: h.usual(keep)}
	return row, len(h.in(h.Month, keep)) > 0 || (row.Usual != nil && *row.Usual != 0)
}

func (h *reflectHistory) pace() *ReflectPace {
	if !h.comparable() {
		return nil
	}
	pace := &ReflectPace{}
	for date, _ := time.Parse("2006-01-02", h.Month+"-01"); date.Format("2006-01") == h.Month; date = date.AddDate(0, 0, 1) {
		day := date.Format("02")
		pace.Usual = append(pace.Usual, h.usualThrough(day, isCategorized))
		if day <= h.Today[8:] {
			pace.Spent = append(pace.Spent, h.spentThrough(h.Month, day, isCategorized))
		}
	}
	return pace
}

func (h *reflectHistory) targetMonths() []string {
	if h.inProgress() {
		return h.monthsBefore(h.Month)
	}
	return h.monthsBefore(addMonths(h.Month, 1))
}

func (h *reflectHistory) targetsReady() bool { return h.complete(h.targetMonths()[2]) }

func (h *reflectHistory) targets(categories []Category) (off []ReflectTarget, closeBy int) {
	off = []ReflectTarget{}
	if !h.targetsReady() {
		return off, 0
	}
	for _, c := range categories {
		if c.Hidden || c.Target == 0 {
			continue
		}
		var spent []int64
		for _, m := range h.targetMonths() {
			spent = append(spent, h.spent(m, inCategory(c.ID)))
		}
		if slices.Min(spent) <= 0 {
			continue
		}
		row := ReflectTarget{CategoryID: c.ID, Name: c.Name, Target: c.Target, Typical: median(spent)}
		if distance(row.Typical, row.Target)*10 > row.Target {
			off = append(off, row)
		} else {
			closeBy++
		}
	}
	slices.SortStableFunc(off, func(a, b ReflectTarget) int {
		return compareDescending(distance(a.Typical, a.Target), distance(b.Typical, b.Target))
	})
	return off, closeBy
}

func median(values []int64) int64 {
	if len(values) == 0 {
		return 0
	}
	sorted := slices.Sorted(slices.Values(values))
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle] + 1) / 2
}

func distance(a, b int64) int64 { return max(a-b, b-a) }

func compareDescending(a, b int64) int {
	switch {
	case a > b:
		return -1
	case a < b:
		return 1
	}
	return 0
}
