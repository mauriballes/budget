package notes

import (
	"regexp"
	"strings"

	"github.com/mauriballes/budget/internal/money"
)

var amountRe = regexp.MustCompile(`(?i)(\d+(?:[.,]\d{1,2})?)`)

func Parse(text string, hintCurrency *string) (amount *int64, currency *string, parseErr *string) {
	text = strings.TrimSpace(text)
	if text == "" {
		msg := "empty note"
		return nil, nil, &msg
	}
	cur := detectCurrency(text)
	if cur == "" && hintCurrency != nil {
		if c, err := money.ParseCurrency(*hintCurrency); err == nil {
			cur = string(c)
		}
	}
	m := amountRe.FindStringSubmatch(text)
	if m == nil {
		msg := "could not find an amount"
		var cptr *string
		if cur != "" {
			cptr = &cur
		}
		return nil, cptr, &msg
	}
	// A bad amount keeps the currency the note named: the user fixes only the amount.
	var cptr *string
	if cur != "" {
		cptr = &cur
	}
	n, err := money.ParseDecimal(m[1])
	if err != nil {
		msg := err.Error()
		return nil, cptr, &msg
	}
	if n <= 0 {
		msg := "amount must be positive"
		return nil, cptr, &msg
	}
	if cptr == nil {
		msg := "could not detect currency"
		return &n, nil, &msg
	}
	return &n, cptr, nil
}

func detectCurrency(text string) string {
	low := strings.ToLower(text)
	switch {
	case strings.Contains(low, "usd") || strings.Contains(text, "$"):
		return "USD"
	case strings.Contains(low, "bob") || strings.Contains(low, "bs") || strings.Contains(low, "bs."):
		return "BOB"
	default:
		return ""
	}
}
