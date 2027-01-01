package money

import "testing"

func TestParseDecimal(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"40", 4000},
		{"40.00", 4000},
		{"40.5", 4050},
		{"40,50", 4050},
		{"0.01", 1},
		{"-12.34", -1234},
		{"2,500", 250000},
		{"2.500", 250000},
		{"1,200.50", 120050},
		{"1.200,50", 120050},
		{"1,234,567.8", 123456780},
	}
	for _, tc := range cases {
		got, err := ParseDecimal(tc.in)
		if err != nil {
			t.Fatalf("%s: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("%s: got %d want %d", tc.in, got, tc.want)
		}
	}
}

func TestParseDecimalRefusesWhatItCannotRead(t *testing.T) {
	for _, in := range []string{"", "x", "1.2345", "0,500", "1,23,456", "1,200,50", "1.200.50", "999999999999999999"} {
		if got, err := ParseDecimal(in); err == nil {
			t.Errorf("%q: got %d, want an error", in, got)
		}
	}
}

func TestFormat(t *testing.T) {
	if Format(4000) != "40.00" {
		t.Fatalf("got %s", Format(4000))
	}
	if Format(-150) != "-1.50" {
		t.Fatalf("got %s", Format(-150))
	}
}
