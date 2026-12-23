package retail

import (
	"encoding/json"
	"testing"
	"time"
)

func TestIntent(t *testing.T) {
	i, e := (Intent{"valid-001", " qa-race ", 1}).Normalize()
	if e != nil || i.SKU != "QA-RACE" {
		t.Fatal(i, e)
	}
	for _, i := range []Intent{{"short", "QA-RACE", 1}, {"valid-001", "bad sku", 1}, {"valid-001", "QA-RACE", 0}, {"valid-001", "QA-RACE", 1001}} {
		if _, e = i.Normalize(); e == nil {
			t.Fatal(i)
		}
	}
}
func TestEnvelope(t *testing.T) {
	o := Order{OrderKey: "valid-001", SKU: "QA-RACE", Quantity: 1, EventID: ID(), RequestID: ID(), Status: "queued", Generation: 1}
	e := eventFor(o, Created)
	b, _ := json.Marshal(e)
	if _, x := ParseCreated(b); x != nil {
		t.Fatal(x)
	}
	e.Version = 2
	b, _ = json.Marshal(e)
	if _, x := ParseCreated(b); x == nil {
		t.Fatal("accepted unsupported version")
	}
	e.Version = 1
	e.OccurredAt = time.Time{}
	b, _ = json.Marshal(e)
	if _, x := ParseCreated(b); x == nil {
		t.Fatal("accepted missing timestamp")
	}
}
func TestAuth(t *testing.T) {
	if !EqualToken("Bearer abc", "abc") || EqualToken("Bearer wrong", "abc") || EqualToken("Bearer ", "") {
		t.Fatal("bad auth")
	}
	id := ID()
	if RequestID(id) != id || RequestID("bad") == "bad" {
		t.Fatal("correlation")
	}
}
