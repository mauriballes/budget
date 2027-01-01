package ledger

import "slices"

const (
	PointRise        = "rise"
	PointOnePurchase = "one_purchase"
	PointTarget      = "target"
	PointBills       = "bills"

	maxPoints = 3
	maxRises  = 2
)

type ReflectPoint struct {
	Kind       string `json:"kind"`
	CategoryID int64  `json:"category_id,omitempty"`
	Name       string `json:"name,omitempty"`
	Amount     int64  `json:"amount"`
	Spent      int64  `json:"spent"`
	Usual      int64  `json:"usual"`
	Purchases  int    `json:"purchases"`
	Percent    int64  `json:"percent"`
}

func (h *reflectHistory) points(categories []Category) []ReflectPoint {
	points := h.rises(categories)
	if point, ok := h.passedTarget(categories, points); ok {
		points = append(points, point)
	}
	if percent := h.billsPercent(categories); percent >= 30 && len(points) < maxPoints {
		points = append(points, ReflectPoint{Kind: PointBills, Percent: percent})
	}
	return points
}

func (h *reflectHistory) rises(categories []Category) []ReflectPoint {
	rises := []ReflectPoint{}
	if !h.comparable() {
		return rises
	}
	total := h.spent(h.Month, isCategorized)
	for _, c := range categories {
		mine := inCategory(c.ID)
		spent, usual := h.spent(h.Month, mine), *h.usual(mine)
		rise := spent - usual
		if rise <= 0 || rise*4 < usual || rise*20 < total {
			continue
		}
		purchases := h.purchases(h.Month, mine)
		rises = append(rises, ReflectPoint{Kind: PointRise, CategoryID: c.ID, Name: c.Name, Amount: rise, Spent: spent, Usual: usual, Purchases: len(purchases)})
	}
	slices.SortStableFunc(rises, func(a, b ReflectPoint) int { return compareDescending(a.Amount, b.Amount) })
	rises = rises[:min(len(rises), maxRises)]
	for n := range rises {
		point := &rises[n]
		purchases := h.purchases(h.Month, inCategory(point.CategoryID))
		if len(purchases) == 0 || point.Usual <= 0 {
			continue
		}
		largest := slices.Max(purchases)
		if largest*10 >= point.Amount*6 && distance(point.Spent-largest, point.Usual)*100 <= point.Usual*15 {
			point.Kind, point.Amount = PointOnePurchase, largest
		}
	}
	return rises
}

func (h *reflectHistory) passedTarget(categories []Category, taken []ReflectPoint) (ReflectPoint, bool) {
	var found ReflectPoint
	if !h.targetsReady() {
		return found, false
	}
	var total, most int64
	for _, m := range h.targetMonths() {
		total += h.spent(m, isCategorized)
	}
	for _, c := range categories {
		if c.Hidden || c.Target == 0 || slices.ContainsFunc(taken, func(p ReflectPoint) bool { return p.CategoryID == c.ID }) {
			continue
		}
		var sum int64
		passed := true
		for _, m := range h.targetMonths() {
			spent := h.spent(m, inCategory(c.ID))
			sum += spent
			passed = passed && spent*5 >= c.Target*6
		}
		if over := sum - 3*c.Target; passed && sum*20 >= total && over > most {
			most = over
			found = ReflectPoint{Kind: PointTarget, CategoryID: c.ID, Name: c.Name, Amount: c.Target}
		}
	}
	return found, most > 0
}

func (h *reflectHistory) billsPercent(categories []Category) int64 {
	moneyIn := h.total(h.Month, isMoneyIn)
	if moneyIn == 0 {
		return 0
	}
	var bills int64
	for _, c := range categories {
		if c.DueDay > 0 {
			bills += h.spent(h.Month, inCategory(c.ID))
		}
	}
	return bills * 100 / moneyIn
}
