package resilience

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type cache[T any] struct {
	mu     sync.RWMutex
	values []T
	at     time.Time
}

func (c *cache[T]) Put(v []T) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.values = append([]T{}, v...)
	c.at = time.Now()
}
func (c *cache[T]) Get(ttl time.Duration) ([]T, int64, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	age := time.Since(c.at)
	if c.at.IsZero() || age > ttl {
		return nil, 0, false
	}
	return append([]T{}, c.values...), age.Milliseconds(), true
}

type Gateway struct {
	Clients                           map[string]*Client
	APIToken, LabToken, InternalToken string
	LabEnabled                        bool
	CacheTTL                          time.Duration
	stocks                            cache[Stock]
	prices                            cache[Price]
	ControlHTTP                       *http.Client
}

func validateProducts(a []Product) error {
	if a == nil {
		return errors.New("missing product array")
	}
	seen := map[string]bool{}
	for _, p := range a {
		if !SKURegex.MatchString(p.SKU) || p.Name == "" || p.Category == "" || seen[p.SKU] {
			return errors.New("invalid product")
		}
		seen[p.SKU] = true
	}
	return nil
}
func validateStocks(a []Stock) error {
	if a == nil {
		return errors.New("missing stock array")
	}
	seen := map[string]bool{}
	for _, p := range a {
		if !SKURegex.MatchString(p.SKU) || p.Available < 0 || seen[p.SKU] {
			return errors.New("invalid stock")
		}
		seen[p.SKU] = true
	}
	return nil
}
func validatePrices(a []Price) error {
	if a == nil {
		return errors.New("missing price array")
	}
	seen := map[string]bool{}
	for _, p := range a {
		if !SKURegex.MatchString(p.SKU) || p.Minor < 1 || p.Minor > 100000000 || p.Currency != "INR" || seen[p.SKU] {
			return errors.New("invalid price")
		}
		seen[p.SKU] = true
	}
	return nil
}

type fetched[T any] struct {
	values []T
	dep    Dependency
}

func fetch[T any](ctx context.Context, c *Client, rid string, validate func([]T) error, stored *cache[T], ttl time.Duration, allowStale bool) fetched[T] {
	var a []T
	e := c.Get(ctx, rid, func(b []byte) error {
		var x []T
		if e := json.Unmarshal(b, &x); e != nil {
			return e
		}
		if e := validate(x); e != nil {
			return e
		}
		a = x
		return nil
	})
	zero := int64(0)
	if e == nil {
		if stored != nil {
			stored.Put(a)
		}
		return fetched[T]{a, Dependency{Source: "live", AgeMS: &zero}}
	}
	if stored != nil && allowStale {
		if v, age, ok := stored.Get(ttl); ok {
			c.CacheHit()
			return fetched[T]{v, Dependency{Source: "stale", AgeMS: &age, Error: e.Error()}}
		}
	}
	return fetched[T]{nil, Dependency{Source: "unavailable", Error: e.Error()}}
}
func (g *Gateway) Snapshot(ctx context.Context, rid string, allowStale bool) CatalogResponse {
	pch := make(chan fetched[Product], 1)
	ich := make(chan fetched[Stock], 1)
	qch := make(chan fetched[Price], 1)
	go func() { pch <- fetch(ctx, g.Clients["catalog"], rid, validateProducts, nil, 0, false) }()
	go func() {
		ich <- fetch(ctx, g.Clients["inventory"], rid, validateStocks, &g.stocks, g.CacheTTL, allowStale)
	}()
	go func() {
		qch <- fetch(ctx, g.Clients["pricing"], rid, validatePrices, &g.prices, g.CacheTTL, allowStale)
	}()
	p, i, q := <-pch, <-ich, <-qch
	v := CatalogResponse{Items: []Item{}, Dependencies: map[string]Dependency{"catalog": p.dep, "inventory": i.dep, "pricing": q.dep}, Degraded: p.dep.Source != "live" || i.dep.Source != "live" || q.dep.Source != "live"}
	if p.dep.Source != "live" {
		v.Error = "required catalog dependency unavailable"
		return v
	}
	stock := map[string]int32{}
	for _, x := range i.values {
		stock[x.SKU] = x.Available
	}
	price := map[string]Price{}
	for _, x := range q.values {
		price[x.SKU] = x
	}
	for _, x := range p.values {
		row := Item{Product: x, InventorySource: "unavailable", PriceSource: "unavailable"}
		if s, ok := stock[x.SKU]; ok {
			row.Available = &s
			row.InventorySource = i.dep.Source
		}
		if z, ok := price[x.SKU]; ok {
			row.PriceMinor = &z.Minor
			row.Currency = &z.Currency
			row.PriceSource = q.dep.Source
		}
		v.Items = append(v.Items, row)
	}
	return v
}
func (g *Gateway) Quote(ctx context.Context, rid string, r QuoteRequest) (Quote, int) {
	s := g.Snapshot(ctx, rid, false)
	q := Quote{SKU: r.SKU, Quantity: r.Quantity, Dependencies: s.Dependencies}
	if s.Degraded {
		q.Reason = "live_dependencies_required"
		return q, 503
	}
	for _, x := range s.Items {
		if x.SKU != r.SKU {
			continue
		}
		switch {
		case !x.Active:
			q.Reason = "inactive_product"
		case x.Available == nil:
			q.Reason = "inventory_record_missing"
		case x.PriceMinor == nil:
			q.Reason = "price_record_missing"
		case *x.Available < r.Quantity:
			q.Reason = "insufficient_stock"
		default:
			q.Eligible = true
			q.Reason = "live_quote_only"
			v := *x.PriceMinor * int64(r.Quantity)
			q.TotalMinor = &v
			q.Currency = x.Currency
		}
		return q, 200
	}
	q.Reason = "unknown_product"
	return q, 200
}
func (g *Gateway) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { out(w, 200, map[string]string{"status": "UP"}) })
	m.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		out(w, 200, map[string]string{"status": "UP", "scope": "gateway only; inspect dependency metrics separately"})
	})
	m.HandleFunc("GET /api/v1/catalog", func(w http.ResponseWriter, r *http.Request) {
		s := g.Snapshot(r.Context(), w.Header().Get("X-Request-ID"), true)
		code := 200
		if s.Error != "" {
			code = 503
		}
		out(w, code, s)
	})
	m.HandleFunc("POST /api/v1/quote", func(w http.ResponseWriter, r *http.Request) {
		var q QuoteRequest
		if e := Decode(w, r, &q); e != nil {
			problem(w, 400, "invalid quote JSON")
			return
		}
		q, e := q.Normalize()
		if e != nil {
			problem(w, 400, e.Error())
			return
		}
		v, n := g.Quote(r.Context(), w.Header().Get("X-Request-ID"), q)
		out(w, n, v)
	})
	m.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		for _, name := range []string{"catalog", "inventory", "pricing"} {
			st := g.Clients[name].Snapshot()
			counters := []struct {
				name  string
				value uint64
			}{
				{"calls", st.Calls}, {"attempts", st.Attempts}, {"retries", st.Retries}, {"successes", st.Successes}, {"failures", st.Failures}, {"timeouts", st.Timeouts}, {"non_retryable", st.NonRetryable}, {"cancelled", st.Cancelled}, {"open_rejected", st.OpenRejected}, {"bulkhead_rejected", st.BulkheadRejected}, {"open_transitions", st.OpenTransitions}, {"half_open_transitions", st.HalfOpenTransitions}, {"close_transitions", st.CloseTransitions}, {"cache_hits", st.CacheHits},
			}
			for _, metric := range counters {
				fmt.Fprintf(w, "edge_dependency_%s_total{dependency=%q} %d\n", metric.name, name, metric.value)
			}
			state := 0
			if st.State == "open" {
				state = 1
			} else if st.State == "half_open" {
				state = 2
			}
			fmt.Fprintf(w, "edge_dependency_in_flight{dependency=%q} %d\nedge_dependency_peak_in_flight{dependency=%q} %d\nedge_dependency_breaker_state{dependency=%q} %d\nedge_dependency_last_latency_ms{dependency=%q} %d\n", name, st.InFlight, name, st.PeakInFlight, name, state, name, st.LastLatencyMS)
		}
	})
	m.HandleFunc("GET /api/v1/resilience", func(w http.ResponseWriter, r *http.Request) {
		s := map[string]Stats{}
		for k, c := range g.Clients {
			s[k] = c.Snapshot()
		}
		out(w, 200, s)
	})
	// Fault control uses a distinct lab token and a separate bounded client; it bypasses data breaker intentionally.
	m.HandleFunc("GET /api/v1/lab/fault/{service}", g.control)
	m.HandleFunc("POST /api/v1/lab/fault/{service}", g.control)
	return Wrap(m, g.APIToken, 5*time.Second)
}
func (g *Gateway) control(w http.ResponseWriter, r *http.Request) {
	if !g.LabEnabled {
		problem(w, 404, "lab controls disabled")
		return
	}
	if !SecretOK(r.Header.Get("X-Lab-Token"), g.LabToken) {
		problem(w, 403, "lab control token required")
		return
	}
	c, ok := g.Clients[r.PathValue("service")]
	if !ok {
		problem(w, 404, "unknown dependency")
		return
	}
	var reader io.Reader
	if r.Method == "POST" {
		var x FaultConfig
		if e := Decode(w, r, &x); e != nil {
			problem(w, 400, "invalid fault JSON")
			return
		}
		b, _ := json.Marshal(x)
		reader = bytes.NewReader(b)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, r.Method, c.base+"/lab/fault", reader)
	if e != nil {
		problem(w, 503, "control unavailable")
		return
	}
	req.Header.Set("Authorization", "Bearer "+g.InternalToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", w.Header().Get("X-Request-ID"))
	h := g.ControlHTTP
	if h == nil {
		h = &http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	res, e := h.Do(req)
	if e != nil {
		problem(w, 503, "control unavailable")
		return
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		problem(w, res.StatusCode, "fault control rejected")
		return
	}
	var x FaultConfig
	if e = json.NewDecoder(io.LimitReader(res.Body, 16384)).Decode(&x); e != nil {
		problem(w, 503, "invalid control response")
		return
	}
	out(w, 200, x)
}
