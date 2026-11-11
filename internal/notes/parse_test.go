package notes

import "testing"

func TestParse(t *testing.T) {
	amt, cur, errp := Parse("almuerzo 40 bs", nil)
	if errp != nil {
		t.Fatal(*errp)
	}
	if amt == nil || *amt != 4000 || cur == nil || *cur != "BOB" {
		t.Fatalf("got %v %v", amt, cur)
	}
	amt, cur, errp = Parse("amazon 12.50 usd", nil)
	if errp != nil || *amt != 1250 || *cur != "USD" {
		t.Fatalf("usd %v %v %v", amt, cur, errp)
	}
	_, _, errp = Parse("no amount here bob", nil)
	if errp == nil {
		t.Fatal("expected parse error")
	}
}
