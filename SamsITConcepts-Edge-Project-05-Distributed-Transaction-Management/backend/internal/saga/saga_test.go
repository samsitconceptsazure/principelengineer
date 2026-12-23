package saga

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestIntent(t *testing.T) {
	i, e := (Intent{"valid-001", " qa-race ", 1, ""}).Normalize()
	if e != nil || i.SKU != "QA-RACE" || i.Scenario != "normal" {
		t.Fatal(i, e)
	}
	for _, i := range []Intent{{"short", "QA-RACE", 1, "normal"}, {"valid-001", "bad sku", 1, "normal"}, {"valid-001", "QA-RACE", 0, "normal"}, {"valid-001", "QA-RACE", 1, "bad"}} {
		if _, e = i.Normalize(); e == nil {
			t.Fatal(i)
		}
	}
}
func TestTransitions(t *testing.T) {
	for _, p := range [][2]string{{"reserve_pending", "charge_pending"}, {"charge_pending", "refund_pending"}, {"refund_pending", "release_pending"}, {"release_pending", "compensated"}} {
		if !allowed(p[0], p[1]) {
			t.Fatal(p)
		}
	}
	if allowed("completed", "refund_pending") || allowed("charge_pending", "completed") {
		t.Fatal("unsafe transition")
	}
	if TokenOK("Bearer other", "secret") || !TokenOK("Bearer secret", "secret") {
		t.Fatal("auth")
	}
}
func TestHTTPAuth(t *testing.T) {
	h := APIHandler(Store{}, Client{}, "local-demo-secret")
	for _, x := range []struct {
		method, path, body, token string
		want                      int
	}{{"GET", "/healthz", "", "", 200}, {"GET", "/api/v1/products", "", "", 401}, {"POST", "/api/v1/orders", `{"invalid":true}`, "local-demo-secret", 400}, {"POST", "/api/v1/orders", `{"order_key":"test-001","sku":"QA-RACE","quantity":1} {}`, "local-demo-secret", 400}} {
		r := httptest.NewRequest(x.method, x.path, strings.NewReader(x.body))
		if x.token != "" {
			r.Header.Set("Authorization", "Bearer "+x.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != x.want || len(w.Header().Get("X-Request-ID")) != 32 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
func testStore(t *testing.T, k string) Store {
	t.Helper()
	url := os.Getenv(k)
	if url == "" {
		t.Skip("requires three isolated seeded TEST_*_URL databases")
	}
	s, e := Open(context.Background(), url)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(s.DB.Close)
	return s
}
func TestDistributedSaga(t *testing.T) {
	inv := testStore(t, "TEST_INVENTORY_URL")
	pay := testStore(t, "TEST_PAYMENTS_URL")
	ord := testStore(t, "TEST_ORDERS_URL")
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	const token = "integration-internal-token"
	iSrv := httptest.NewServer(InventoryHandler(inv, token))
	defer iSrv.Close()
	pSrv := httptest.NewServer(PaymentHandler(pay, token))
	defer pSrv.Close()
	c := Client{InventoryURL: iSrv.URL, PaymentURL: pSrv.URL, Token: token}
	stock := func(sku string) int32 {
		var n int32
		if e := inv.DB.QueryRow(ctx, "SELECT available FROM products WHERE sku=$1", sku).Scan(&n); e != nil {
			t.Fatal(e)
		}
		return n
	}
	create := func(key, sku, scenario string) Saga {
		o, e := ord.Create(ctx, Intent{key, sku, 1, scenario}, ID())
		if e != nil {
			t.Fatal(e)
		}
		return o
	}
	for _, x := range []struct {
		key, scenario, terminal, res, payment string
		delta                                 int32
	}{{"normal-order", "normal", "completed", "confirmed", "charged", 1}, {"decline-order", "payment_decline", "compensated", "released", "declined", 0}, {"refund-order", "fulfillment_failure", "compensated", "released", "refunded", 0}} {
		before := stock("QA-SAGA")
		o := create(x.key, "QA-SAGA", x.scenario)
		repeat, e := ord.Create(ctx, Intent{o.OrderKey, o.SKU, 1, o.Scenario}, ID())
		if e != nil || repeat.RequestID != o.RequestID {
			t.Fatal(repeat, e)
		}
		if _, e = ord.Create(ctx, Intent{o.OrderKey, o.SKU, 2, o.Scenario}, ID()); !errors.Is(e, ErrConflict) {
			t.Fatal(e)
		}
		for j := 0; j < 6; j++ {
			v, e := ord.Claim(ctx, 8*time.Second)
			if errors.Is(e, ErrNotFound) {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			d, e := c.Step(ctx, v)
			if e != nil {
				t.Fatal(e)
			}
			if e = ord.Advance(ctx, v, d.Next, d.Reason, d.Action, d.Price); e != nil {
				t.Fatal(e)
			}
		}
		v, e := ord.Get(ctx, o.OrderKey)
		if e != nil || v.State != x.terminal {
			t.Fatal(v, e)
		}
		r, e := inv.Reservation(ctx, o.OrderKey)
		if e != nil || r.Status != x.res {
			t.Fatal(r, e)
		}
		p, e := pay.Payment(ctx, o.OrderKey)
		if e != nil || p.Status != x.payment {
			t.Fatal(p, e)
		}
		if stock("QA-SAGA") != before-x.delta {
			t.Fatal("stock invariant")
		}
		var n int
		_ = pay.DB.QueryRow(ctx, "SELECT count(*) FROM ledger WHERE order_key=$1", o.OrderKey).Scan(&n)
		want := 1
		if x.payment == "declined" {
			want = 0
		}
		if x.payment == "refunded" {
			want = 2
		}
		if n != want {
			t.Fatal(n, want)
		}
		t.Logf("%s -> %s; inventory %s, payment %s, stock delta %d, ledger rows %d", x.scenario, v.State, r.Status, p.Status, x.delta, n)
	}
	// Real remote charge committed; lease expires before state transition. Old fence cannot advance; duplicate charge is safe.
	o := create("lease-crash-01", "QA-SAGA", "normal")
	v, e := ord.Claim(ctx, 8*time.Second)
	if e != nil {
		t.Fatal(e)
	}
	d, e := c.Step(ctx, v)
	if e != nil {
		t.Fatal(e)
	}
	if e = ord.Advance(ctx, v, d.Next, d.Reason, d.Action, d.Price); e != nil {
		t.Fatal(e)
	}
	v, e = ord.Claim(ctx, 100*time.Millisecond)
	if e != nil {
		t.Fatal(e)
	}
	d, e = c.Step(ctx, v)
	if e != nil {
		t.Fatal(e)
	}
	time.Sleep(160 * time.Millisecond)
	next, e := ord.Claim(ctx, 8*time.Second)
	if e != nil {
		t.Fatal(e)
	}
	if e = ord.Advance(ctx, v, d.Next, d.Reason, d.Action, d.Price); !errors.Is(e, ErrLeaseLost) {
		t.Fatalf("stale fence: %v", e)
	}
	d, e = c.Step(ctx, next)
	if e != nil {
		t.Fatal(e)
	}
	if e = ord.Advance(ctx, next, d.Next, d.Reason, d.Action, d.Price); e != nil {
		t.Fatal(e)
	}
	v, e = ord.Claim(ctx, 8*time.Second)
	if e != nil {
		t.Fatal(e)
	}
	d, e = c.Step(ctx, v)
	if e != nil {
		t.Fatal(e)
	}
	if e = ord.Advance(ctx, v, d.Next, d.Reason, d.Action, d.Price); e != nil {
		t.Fatal(e)
	}
	var n int
	e = pay.DB.QueryRow(ctx, "SELECT count(*) FROM ledger WHERE order_key=$1 AND operation='charge'", o.OrderKey).Scan(&n)
	if e != nil || n != 1 {
		t.Fatal(n, e)
	}
	t.Log("expired lease; stale fence rejected; repeated remote charge produced one ledger row")
	// concurrent inventory reservations under row lock
	if stock("QA-RACE") != 5 {
		t.Fatal("fresh isolated database required")
	}
	var wg sync.WaitGroup
	out := make(chan Reservation, 8)
	errs := make(chan error, 8)
	for j := 0; j < 8; j++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			v, e := inv.Reserve(ctx, Intent{fmt.Sprintf("race-order-%02d", n), "QA-RACE", 1, "normal"})
			out <- v
			errs <- e
		}(j)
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
	var winner Reservation
	for v := range out {
		counts[v.Status]++
		if v.Status == "reserved" {
			winner = v
		}
	}
	if counts["reserved"] != 5 || counts["rejected"] != 3 || stock("QA-RACE") != 0 {
		t.Fatal(counts)
	}
	for j := 0; j < 2; j++ {
		v, e := inv.FinishReservation(ctx, winner.OrderKey, "release")
		if e != nil || v.Status != "released" {
			t.Fatal(v, e)
		}
	}
	if stock("QA-RACE") != 1 {
		t.Fatal("double release")
	}
	t.Log("8 concurrent reservations: 5 reserved, 3 rejected; repeated compensation restored one unit only")
}
