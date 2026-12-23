package retail

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"
)

func TestStoreIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires isolated seeded TEST_DATABASE_URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	s, e := Open(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer s.DB.Close()
	getStock := func(sku string) int32 {
		var n int32
		if e := s.DB.QueryRow(ctx, "SELECT available FROM products WHERE sku=$1", sku).Scan(&n); e != nil {
			t.Fatal(e)
		}
		return n
	}
	raw := func(o Order) []byte {
		var b []byte
		if e := s.DB.QueryRow(ctx, "SELECT payload FROM outbox WHERE event_id=$1", o.EventID).Scan(&b); e != nil {
			t.Fatal(e)
		}
		return b
	}
	create := func(key, sku string, q int32) Order {
		o, e := s.Create(ctx, Intent{key, sku, q}, ID())
		if e != nil {
			t.Fatal(e)
		}
		return o
	}
	base := getStock("QA-RACE")
	if base != 5 {
		t.Fatalf("fresh DB requires race stock 5, got %d", base)
	}
	// Create and replay stable intent, atomic outbox; changed payload conflicts.
	o := create("race-order-00", "QA-RACE", 1)
	r, e := s.Create(ctx, Intent{o.OrderKey, o.SKU, o.Quantity}, ID())
	if e != nil || r.EventID != o.EventID {
		t.Fatal(r, e)
	}
	_, e = s.Create(ctx, Intent{o.OrderKey, o.SKU, 2}, ID())
	if !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	var n int
	if e = s.DB.QueryRow(ctx, "SELECT count(*) FROM outbox WHERE order_key=$1", o.OrderKey).Scan(&n); e != nil || n != 1 {
		t.Fatal("expected one outbox", n, e)
	}
	// Failed publish does not mark outbox.
	_, e = s.PublishOne(ctx, func(context.Context, Outbox) error { return errors.New("broker unavailable") })
	if e == nil {
		t.Fatal("expected publish error")
	}
	if e = s.DB.QueryRow(ctx, "SELECT count(*) FROM outbox WHERE published_at IS NOT NULL").Scan(&n); e != nil || n != 0 {
		t.Fatal(n, e)
	}
	// Eight simultaneous valid events for five units.
	orders := []Order{o}
	for j := 1; j < 8; j++ {
		orders = append(orders, create(fmt.Sprintf("race-order-%02d", j), "QA-RACE", 1))
	}
	var wg sync.WaitGroup
	out := make(chan string, 8)
	errs := make(chan error, 8)
	for _, o := range orders {
		b := raw(o)
		wg.Add(1)
		go func() { defer wg.Done(); v, e := s.Process(ctx, b, 1, Faults{}); out <- v; errs <- e }()
	}
	wg.Wait()
	close(out)
	close(errs)
	for e := range errs {
		if e != nil {
			t.Error(e)
		}
	}
	counts := map[string]int{}
	for v := range out {
		counts[v]++
	}
	if counts["completed"] != 5 || counts["rejected"] != 3 || getStock("QA-RACE") != 0 {
		t.Fatal(counts)
	}
	t.Logf("8 concurrent consumers: %v; remaining stock=0", counts)
	// Post-commit duplicate and concurrent same event: no second stock effect.
	o = create("duplicate-order-01", "QA-LOAD", 2)
	b := raw(o)
	before := getStock(o.SKU)
	wg = sync.WaitGroup{}
	errs = make(chan error, 2)
	out = make(chan string, 2)
	for j := 0; j < 2; j++ {
		wg.Add(1)
		go func() { defer wg.Done(); v, e := s.Process(ctx, b, 1, Faults{}); out <- v; errs <- e }()
	}
	wg.Wait()
	close(out)
	close(errs)
	for e := range errs {
		if e != nil {
			t.Error(e)
		}
	}
	counts = map[string]int{}
	for v := range out {
		counts[v]++
	}
	if counts["completed"] != 1 || counts["duplicate"] != 1 || getStock(o.SKU) != before-2 {
		t.Fatal(counts)
	}
	t.Log("same event processed concurrently: one effect and one duplicate")
	o = create("retry-order-01", "QA-RETRY", 1)
	b = raw(o)
	f := Faults{TransientSKU: o.SKU, TransientAttempts: 2, MaxAttempts: 3}
	for j := uint64(1); j <= 2; j++ {
		_, e = s.Process(ctx, b, j, f)
		if !errors.Is(e, ErrRetry) {
			t.Fatal(e)
		}
	}
	v, e := s.Process(ctx, b, 3, f)
	if e != nil || v != "completed" {
		t.Fatal(v, e)
	}
	o = create("failed-order-001", "QA-DLQ", 1)
	b = raw(o)
	before = getStock(o.SKU)
	f = Faults{PermanentSKU: o.SKU, MaxAttempts: 3}
	v, e = s.Process(ctx, b, 3, f)
	if e != nil || v != "failed" || getStock(o.SKU) != before {
		t.Fatal(v, e)
	}
	replay, e := s.Replay(ctx, o.OrderKey, ID())
	if e != nil || replay.Generation != 2 || replay.EventID == o.EventID {
		t.Fatal(replay, e)
	}
	v, e = s.Process(ctx, b, 4, Faults{})
	if v != "duplicate" || e != nil {
		t.Fatal(v, e)
	}
	v, e = s.Process(ctx, raw(replay), 1, Faults{})
	if e != nil || v != "completed" || getStock(o.SKU) != before-1 {
		t.Fatal(v, e)
	}
	t.Log("failed event DLQ -> replay generation 2 -> completed; previous event duplicate")
	// Malformed event quarantined exactly once; no order mutated.
	bad := []byte(`{"version":999}`)
	for j := 0; j < 2; j++ {
		v, e = s.Process(ctx, bad, 1, Faults{})
		if e != nil || v != "quarantined" {
			t.Fatal(v, e)
		}
	}
	if e = s.DB.QueryRow(ctx, "SELECT count(*) FROM dead_letters WHERE reason='invalid_event'").Scan(&n); e != nil || n != 1 {
		t.Fatal(n, e)
	}
	// Current event ID but corrupted payload quarantined; legitimate message still processable.
	o = create("corrupted-order", "QA-LOAD", 1)
	b = raw(o)
	var ev Event
	_ = json.Unmarshal(b, &ev)
	ev.Quantity = 2
	wrong, _ := json.Marshal(ev)
	v, e = s.Process(ctx, wrong, 1, Faults{})
	if e != nil || v != "quarantined" {
		t.Fatal(v, e)
	}
	v, e = s.Process(ctx, b, 1, Faults{})
	if e != nil || v != "completed" {
		t.Fatal(v, e)
	}
	t.Log("malformed/mismatched messages quarantined without preventing legitimate event")
}
