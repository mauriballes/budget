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

func TestFormat(t *testing.T) {
	if Format(4000) != "40.00" {
		t.Fatalf("got %s", Format(4000))
	}
	if Format(-150) != "-1.50" {
		t.Fatalf("got %s", Format(-150))
	}
}
