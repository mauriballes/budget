package money

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Currency string

const (
	BOB Currency = "BOB"
	USD Currency = "USD"
)

func ParseCurrency(s string) (Currency, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "BOB":
		return BOB, nil
	case "USD":
		return USD, nil
	default:
		return "", fmt.Errorf("unsupported currency %q", s)
	}
}

func (c Currency) Valid() bool {
	return c == BOB || c == USD
}

var (
	plainAmount       = regexp.MustCompile(`^(\d+)(?:[.,](\d{1,2}))?$`)
	commaGroupsAmount = regexp.MustCompile(`^([1-9]\d{0,2}(?:,\d{3})+)(?:\.(\d{1,2}))?$`)
	dotGroupsAmount   = regexp.MustCompile(`^([1-9]\d{0,2}(?:\.\d{3})+)(?:,(\d{1,2}))?$`)
)

func ParseDecimal(s string) (int64, error) {
	unsigned, negative := strings.CutPrefix(strings.TrimSpace(s), "-")
	for _, format := range []*regexp.Regexp{plainAmount, commaGroupsAmount, dotGroupsAmount} {
		parts := format.FindStringSubmatch(unsigned)
		if parts == nil {
			continue
		}
		major := strings.NewReplacer(",", "", ".", "").Replace(parts[1])
		minor := (parts[2] + "00")[:2]
		n, err := strconv.ParseInt(major+minor, 10, 64)
		if err != nil {
			break
		}
		if negative {
			n = -n
		}
		return n, nil
	}
	return 0, fmt.Errorf("invalid amount %q", s)
}

func Format(minor int64) string {
	neg := ""
	if minor < 0 {
		neg = "-"
		minor = -minor
	}
	return fmt.Sprintf("%s%d.%02d", neg, minor/100, minor%100)
}

type Balance struct {
	Currency string `json:"currency"`
	Amount   int64  `json:"amount"`
}
