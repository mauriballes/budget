package notes

import (
	"errors"
	"regexp"
	"strings"

	"app/internal/money"
)

const number = `\d+(?:[.,]\d+)*`

var (
	tokenRe  = regexp.MustCompile(`(?i)` + number + `|\$us|us\$|\$|bs\.|\p{L}+|\S`)
	numberRe = regexp.MustCompile(`^` + number + `$`)

	errNoAmount    = errors.New("could not find an amount")
	errManyAmounts = errors.New("more than one number could be the amount")
)

var currencyOf = map[string]money.Currency{
	"$": money.USD, "$us": money.USD, "us$": money.USD, "usd": money.USD, "usdt": money.USD,
	"bs": money.BOB, "bs.": money.BOB, "bob": money.BOB,
}

func Parse(text string, hintCurrency *string) (amount *int64, currency *string, parseErr *string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, nil, ref("empty note")
	}
	written, cur, err := findAmount(tokenRe.FindAllString(strings.ToLower(text), -1))
	if cur == "" && hintCurrency != nil {
		if c, err := money.ParseCurrency(*hintCurrency); err == nil {
			cur = c
		}
	}
	if cur != "" {
		currency = ref(string(cur))
	}
	if err != nil {
		return nil, currency, ref(err.Error())
	}
	n, err := money.ParseDecimal(written)
	if err != nil {
		return nil, currency, ref(err.Error())
	}
	if n <= 0 {
		return nil, currency, ref("amount must be positive")
	}
	if currency == nil {
		return &n, nil, ref("could not detect currency")
	}
	return &n, currency, nil
}

func findAmount(tokens []string) (string, money.Currency, error) {
	var all, withCurrency []string
	named := map[money.Currency]bool{}
	for i, token := range tokens {
		if c, ok := currencyOf[token]; ok {
			named[c] = true
		}
		if !numberRe.MatchString(token) {
			continue
		}
		all = append(all, token)
		if nextToCurrency(tokens, i) {
			withCurrency = append(withCurrency, token)
		}
	}
	var currency money.Currency
	if len(named) == 1 {
		for c := range named {
			currency = c
		}
	}
	candidates := withCurrency
	if len(candidates) == 0 {
		candidates = all
	}
	switch len(candidates) {
	case 0:
		return "", currency, errNoAmount
	case 1:
		return candidates[0], currency, nil
	}
	return "", currency, errManyAmounts
}

func nextToCurrency(tokens []string, i int) bool {
	if i > 0 {
		if _, ok := currencyOf[tokens[i-1]]; ok {
			return true
		}
	}
	if i+1 < len(tokens) {
		if _, ok := currencyOf[tokens[i+1]]; ok {
			return true
		}
	}
	return false
}

func ref(s string) *string { return &s }
