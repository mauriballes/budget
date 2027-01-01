package notes

import "testing"

func TestParse(t *testing.T) {
	const many = "more than one number could be the amount"
	cases := []struct {
		text     string
		amount   int64
		currency string
		err      string
	}{
		{"almuerzo 40 bs", 4000, "BOB", ""},
		{"almuerzo 40,50 bs", 4050, "BOB", ""},
		{"amazon 12.50 usd", 1250, "USD", ""},
		{"pan 15bs", 1500, "BOB", ""},
		{"pan Bs.40", 4000, "BOB", ""},
		{"pan Bs. 40", 4000, "BOB", ""},
		{"libro $us 50", 5000, "USD", ""},
		{"libro US$50", 5000, "USD", ""},
		{"wallet 12 usdt", 1200, "USD", ""},

		{"alquiler 2,500 bs", 250000, "BOB", ""},
		{"alquiler 2.500 bs", 250000, "BOB", ""},
		{"laptop 1.200 usd", 120000, "USD", ""},
		{"laptop 1,200.50 usd", 120050, "USD", ""},
		{"laptop 1.200,50 usd", 120050, "USD", ""},

		{"2 cafes 40 bs", 4000, "BOB", ""},
		{"pan 20 bs, 3 bolsas", 2000, "BOB", ""},
		{"coca 7up bs 12", 1200, "BOB", ""},
		{"pago del 5 de enero 300 bs", 30000, "BOB", ""},

		{"2 cafes 40", 0, "", many},
		{"almuerzo 40 bs y taxi 10 bs", 0, "BOB", many},
		{"mesa 5 bs 40", 0, "BOB", many},
		{"cambio 100 usd a 690 bs", 0, "", many},
		{"oro 1.2345 usd", 0, "USD", `invalid amount "1.2345"`},

		{"subscriptions 15", 1500, "", "could not detect currency"},
		{"pubs 20", 2000, "", "could not detect currency"},
		{"no amount here bob", 0, "BOB", "could not find an amount"},
		{"pan 0 bs", 0, "BOB", "amount must be positive"},
		{" ", 0, "", "empty note"},
	}
	for _, tc := range cases {
		amount, currency, err := Parse(tc.text, nil)
		if got := value(amount); got != tc.amount {
			t.Errorf("%q: amount %d, want %d", tc.text, got, tc.amount)
		}
		if got := value(currency); got != tc.currency {
			t.Errorf("%q: currency %q, want %q", tc.text, got, tc.currency)
		}
		if got := value(err); got != tc.err {
			t.Errorf("%q: error %q, want %q", tc.text, got, tc.err)
		}
	}
}

func TestParseUsesTheHintOnlyWhenTheNoteNamesNoCurrency(t *testing.T) {
	hint := "USD"
	if _, currency, _ := Parse("subscriptions 15", &hint); value(currency) != "USD" {
		t.Errorf("no currency in the note: got %q, want USD", value(currency))
	}
	if _, currency, _ := Parse("pan 15 bs", &hint); value(currency) != "BOB" {
		t.Errorf("bs in the note: got %q, want BOB", value(currency))
	}
}

func value[T any](p *T) (v T) {
	if p != nil {
		v = *p
	}
	return v
}
