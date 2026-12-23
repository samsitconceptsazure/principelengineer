package resilience

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func fast() Config {
	return Config{50 * time.Millisecond, 400 * time.Millisecond, 3, 5 * time.Millisecond, 0, 3, 80 * time.Millisecond, 2}
}
func kind(e error) string {
	var f Failure
	if errors.As(e, &f) {
		return f.Kind
	}
	if e == nil {
		return ""
	}
	return e.Error()
}
func validJSON(b []byte) error {
	if !json.Valid(b) {
		return errors.New("bad JSON")
	}
	return nil
}
func TestRetriesAndNonRetry(t *testing.T) {
	var failed atomic.Int32
	var code atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failed.Add(1) <= 2 {
			w.WriteHeader(503)
			return
		}
		n := code.Load()
		if n != 0 {
			w.WriteHeader(int(n))
			return
		}
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()
	c := NewClient("test", srv.URL, "local-token", fast())
	if e := c.Get(context.Background(), ID(), validJSON); e != nil {
		t.Fatal(e)
	}
	s := c.Snapshot()
	if s.Attempts != 3 || s.Retries != 2 || s.Successes != 1 {
		t.Fatal(s)
	}
	code.Store(400)
	if e := c.Get(context.Background(), ID(), validJSON); kind(e) != "http_400" {
		t.Fatal(e)
	}
	s = c.Snapshot()
	if s.Attempts != 4 || s.Retries != 2 || s.NonRetryable != 1 || s.State != "closed" {
		t.Fatal(s)
	}
	t.Log("503 twice -> success on attempt 3; HTTP 400 made exactly one attempt, no retry")
}
func TestBreakerProbe(t *testing.T) {
	var fail atomic.Bool
	fail.Store(true)
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			w.WriteHeader(503)
			return
		}
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()
	cfg := fast()
	cfg.AttemptTimeout = 250 * time.Millisecond
	cfg.Budget = 900 * time.Millisecond
	c := NewClient("test", srv.URL, "local-token", cfg)
	for j := 0; j < 3; j++ {
		if kind(c.Get(context.Background(), ID(), validJSON)) != "http_503" {
			t.Fatal("expected 503")
		}
	}
	s := c.Snapshot()
	if s.State != "open" || s.Attempts != 9 || s.OpenTransitions != 1 {
		t.Fatal(s)
	}
	if kind(c.Get(context.Background(), ID(), validJSON)) != "circuit_open" || c.Snapshot().Attempts != 9 {
		t.Fatal("open sent request")
	}
	time.Sleep(100 * time.Millisecond)
	fail.Store(false)
	done := make(chan error, 1)
	go func() { done <- c.Get(context.Background(), ID(), validJSON) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("missing half-open probe")
	}
	if kind(c.Get(context.Background(), ID(), validJSON)) != "circuit_open" {
		close(release)
		t.Fatal("parallel probe admitted")
	}
	close(release)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	s = c.Snapshot()
	if s.State != "closed" || s.HalfOpenTransitions != 1 || s.CloseTransitions != 1 || s.Attempts != 10 {
		t.Fatal(s)
	}
	t.Log("breaker opened after 3 failed logical calls / 9 attempts; open sent zero attempts; one half-open probe closed circuit")
}
func TestBulkheadIsolation(t *testing.T) {
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		<-release
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("[]")) }))
	defer good.Close()
	cfg := fast()
	cfg.AttemptTimeout = 500 * time.Millisecond
	cfg.Budget = time.Second
	c := NewClient("slow", srv.URL, "token", cfg)
	other := NewClient("healthy", good.URL, "token", cfg)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for j := 0; j < 2; j++ {
		wg.Add(1)
		go func() { defer wg.Done(); errs <- c.Get(context.Background(), ID(), validJSON) }()
	}
	<-entered
	<-entered
	if e := c.Get(context.Background(), ID(), validJSON); kind(e) != "bulkhead_full" {
		close(release)
		t.Fatal(e)
	}
	if e := other.Get(context.Background(), ID(), validJSON); e != nil {
		close(release)
		t.Fatal(e)
	}
	close(release)
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	s := c.Snapshot()
	if s.PeakInFlight != 2 || s.BulkheadRejected != 1 || s.State != "closed" || s.InFlight != 0 {
		t.Fatal(s)
	}
	t.Log("bulkhead capacity 2; third call rejected immediately; unrelated dependency successful")
}
func TestTimeoutAndMalformed(t *testing.T) {
	var malformed atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if malformed.Load() {
			_, _ = w.Write([]byte("{bad"))
			return
		}
		select {
		case <-r.Context().Done():
		case <-time.After(500 * time.Millisecond):
		}
	}))
	defer srv.Close()
	c := NewClient("slow", srv.URL, "token", fast())
	start := time.Now()
	if e := c.Get(context.Background(), ID(), validJSON); kind(e) != "attempt_timeout" {
		t.Fatal(e)
	}
	if time.Since(start) > 450*time.Millisecond {
		t.Fatal("budget exceeded")
	}
	s := c.Snapshot()
	if s.Timeouts != 3 || s.Attempts != 3 {
		t.Fatal(s)
	}
	malformed.Store(true)
	if e := c.Get(context.Background(), ID(), validJSON); kind(e) != "invalid_dependency_response" {
		t.Fatal(e)
	}
	if c.Snapshot().Attempts != 4 {
		t.Fatal("invalid response retried")
	}
	t.Log("3 timeout attempts bounded by budget; malformed response counted as breaker failure without retry")
}
func TestCacheAndQuote(t *testing.T) {
	var down atomic.Bool
	p := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"sku":"QA-LOAD","name":"Test","category":"Lab","active":true}]`))
	}))
	defer p.Close()
	i := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			w.WriteHeader(503)
			return
		}
		_, _ = w.Write([]byte(`[{"sku":"QA-LOAD","available":10}]`))
	}))
	defer i.Close()
	q := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"sku":"QA-LOAD","price_minor":100,"currency":"INR"}]`))
	}))
	defer q.Close()
	g := &Gateway{Clients: map[string]*Client{"catalog": NewClient("catalog", p.URL, "t", fast()), "inventory": NewClient("inventory", i.URL, "t", fast()), "pricing": NewClient("pricing", q.URL, "t", fast())}, CacheTTL: 150 * time.Millisecond}
	v := g.Snapshot(context.Background(), ID(), true)
	if v.Degraded || len(v.Items) != 1 || *v.Items[0].Available != 10 {
		t.Fatal(v)
	}
	down.Store(true)
	v = g.Snapshot(context.Background(), ID(), true)
	if !v.Degraded || v.Dependencies["inventory"].Source != "stale" || *v.Items[0].Available != 10 {
		t.Fatal(v)
	}
	quote, n := g.Quote(context.Background(), ID(), QuoteRequest{"QA-LOAD", 1})
	if n != 503 || quote.Eligible || quote.TotalMinor != nil {
		t.Fatal(quote, n)
	}
	time.Sleep(180 * time.Millisecond)
	v = g.Snapshot(context.Background(), ID(), true)
	if v.Dependencies["inventory"].Source != "unavailable" || v.Items[0].Available != nil {
		t.Fatal(v)
	}
	t.Log("warm cache stale fallback; quote fails closed; expired cache becomes null, never fabricated stock")
}
func TestAuthAndFaultControl(t *testing.T) {
	f := NewFault()
	if _, e := f.Set(FaultConfig{Mode: "delay", DelayMS: 6000}); e == nil {
		t.Fatal("unbounded fault")
	}
	h := (&Gateway{APIToken: "external-demo", LabEnabled: true, LabToken: "lab-demo"}).Handler()
	for _, tc := range []struct {
		path, token string
		want        int
	}{{"/healthz", "", 200}, {"/api/v1/resilience", "", 401}, {"/api/v1/lab/fault/inventory", "external-demo", 403}} {
		r := httptest.NewRequest("GET", tc.path, nil)
		if tc.token != "" {
			r.Header.Set("Authorization", "Bearer "+tc.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
func TestRealDatabaseServices(t *testing.T) {
	cfg := DefaultConfig()
	clients := map[string]*Client{}
	for _, role := range []string{"catalog", "inventory", "pricing"} {
		key := map[string]string{"catalog": "TEST_CATALOG_URL", "inventory": "TEST_INVENTORY_URL", "pricing": "TEST_PRICING_URL"}[role]
		url := os.Getenv(key)
		if url == "" {
			t.Skip("set three isolated TEST_*_URL databases")
		}
		var db *pgxpool.Pool
		db, e := Open(context.Background(), url)
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(db.Close)
		srv := httptest.NewServer(DomainHandler(role, db, "internal-test-token", NewFault(), true))
		t.Cleanup(srv.Close)
		clients[role] = NewClient(role, srv.URL, "internal-test-token", cfg)
	}
	g := &Gateway{Clients: clients, CacheTTL: time.Second}
	ctx := context.Background()
	v := g.Snapshot(ctx, ID(), true)
	if v.Degraded || len(v.Items) != 11 {
		t.Fatal(v)
	}
	x, n := g.Quote(ctx, ID(), QuoteRequest{"QA-LOAD", 2})
	if n != 200 || !x.Eligible || *x.TotalMinor != 200 {
		t.Fatal(x, n)
	}
	for _, q := range []struct {
		sku    string
		qty    int32
		reason string
	}{{"QA-LOW", 3, "insufficient_stock"}, {"PER-002", 1, "inactive_product"}, {"QA-NOSTOCK", 1, "inventory_record_missing"}, {"NO-SUCH", 1, "unknown_product"}} {
		x, n := g.Quote(ctx, ID(), QuoteRequest{q.sku, q.qty})
		if n != 200 || x.Eligible || x.Reason != q.reason {
			t.Fatal(x, n)
		}
	}
	t.Log("real PostgreSQL + 3 HTTP services: 11 products, eligible quote 200 paise, four business rejection paths")
}
