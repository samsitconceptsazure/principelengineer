package platform

import (
	"context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

func TestValidation(t *testing.T) {
	for _, s := range []string{"", "!bad", "ab", "ABC DEF"} {
		if _, e := SKU(s); status.Code(e) != codes.InvalidArgument {
			t.Errorf("SKU accepted %q", s)
		}
	}
	if s, e := SKU(" qa-race "); e != nil || s != "QA-RACE" {
		t.Fatal(s, e)
	}
	for _, q := range []int32{0, -1, 1001} {
		if Quantity(q) == nil {
			t.Fatal(q)
		}
	}
	if Quantity(1000) != nil {
		t.Fatal("valid quantity")
	}
	if _, e := Key("tiny"); e == nil {
		t.Fatal("short key")
	}
	if n, e := Limit(0); n != 50 || e != nil {
		t.Fatal(n, e)
	}
}
func TestTokenAndCorrelation(t *testing.T) {
	if EqualToken("Bearer wrong", "secret") || !EqualToken("Bearer secret", "secret") {
		t.Fatal("token comparison")
	}
	id := ID(WithID(context.Background(), "bad"))
	if len(id) != 24 || id == "bad" {
		t.Fatal(id)
	}
	if ID(WithID(context.Background(), id)) != id {
		t.Fatal("lost ID")
	}
}
