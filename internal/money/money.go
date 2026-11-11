package money

import (
	"fmt"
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

// ParseDecimal converts a decimal string like "40", "40.5", "40,50" to minor units.
func ParseDecimal(s string) (int64, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", ".")
	if s == "" {
		return 0, fmt.Errorf("empty amount")
	}
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, fmt.Errorf("invalid amount %q", s)
	}
	var major int64
	for _, ch := range parts[0] {
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("invalid amount %q", s)
		}
		major = major*10 + int64(ch-'0')
	}
	var minor int64
	if len(parts) == 2 {
		frac := parts[1]
		if len(frac) > 2 {
			return 0, fmt.Errorf("invalid amount %q", s)
		}
		for len(frac) < 2 {
			frac += "0"
		}
		for _, ch := range frac {
			if ch < '0' || ch > '9' {
				return 0, fmt.Errorf("invalid amount %q", s)
			}
			minor = minor*10 + int64(ch-'0')
		}
	}
	n := major*100 + minor
	if neg {
		n = -n
	}
	return n, nil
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
