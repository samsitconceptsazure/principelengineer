package engine

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func sample(key string) Input { return Input{Key: key, SKU: "qa-load", Quantity: 1, Store: "store-1"} }
func TestValidateBatch(t *testing.T) {
	for _, i := range []Input{{Key: "short", SKU: "QA-LOAD", Quantity: 1, Store: "S1"}, {Key: "valid-key", SKU: "!", Quantity: 1, Store: "S1"}, {Key: "valid-key", SKU: "QA-LOAD", Quantity: 0, Store: "S1"}, {Key: "valid-key", SKU: "QA-LOAD", Quantity: 1, Store: "!"}} {
		if ValidateBatch([]Input{i}) == nil {
			t.Fatalf("accepted %+v", i)
		}
	}
	data := []Input{sample("key-0001")}
	if e := ValidateBatch(data); e != nil || data[0].SKU != "QA-LOAD" || data[0].Store != "STORE-1" {
		t.Fatalf("validation %v %+v", e, data)
	}
	if ValidateBatch(nil) == nil || ValidateBatch([]Input{sample("key-0001"), sample("key-0001")}) == nil || ValidateBatch(make([]Input, 101)) == nil {
		t.Fatal("invalid batch accepted")
	}
}

type fakeProcessor struct {
	mu           sync.Mutex
	pending      map[int64]bool
	active, peak int
	retry        bool
	delay        time.Duration
}

func fake(n int, delay time.Duration) *fakeProcessor {
	f := &fakeProcessor{pending: map[int64]bool{}, delay: delay}
	for i := 1; i <= n; i++ {
		f.pending[int64(i)] = true
	}
	return f
}
func (f *fakeProcessor) PendingIDs(ctx context.Context, limit int) ([]int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ids := []int64{}
	for id := range f.pending {
		ids = append(ids, id)
		if len(ids) == limit {
			break
		}
	}
	return ids, ctx.Err()
}
func (f *fakeProcessor) Process(ctx context.Context, id int64) (bool, error) {
	f.mu.Lock()
	if !f.pending[id] {
		f.mu.Unlock()
		return false, nil
	}
	f.active++
	if f.active > f.peak {
		f.peak = f.active
	}
	retry := f.retry
	f.retry = false
	f.mu.Unlock()
	defer func() { f.mu.Lock(); f.active--; f.mu.Unlock() }()
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case <-time.After(f.delay):
	}
	if retry {
		return false, errors.New("transient")
	}
	f.mu.Lock()
	delete(f.pending, id)
	f.mu.Unlock()
	return true, nil
}
func waitFor(t *testing.T, timeout time.Duration, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(time.Millisecond * 5)
	}
	t.Fatal("condition timed out")
}
func TestBoundedWorkersAndRetry(t *testing.T) {
	f := fake(40, 10*time.Millisecond)
	f.retry = true
	p := NewPool(Config{Workers: 4, Queue: 3, Poll: 5 * time.Millisecond, Timeout: time.Second}, f)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { p.Run(ctx); close(done) }()
	defer func() { cancel(); <-done }()
	waitFor(t, 4*time.Second, func() bool {
		m := p.Metrics()
		if m.Active > 4 || m.Queued > 3 || m.Scheduled > 7 {
			t.Fatalf("unbounded %+v", m)
		}
		return m.Decisions == 40 && m.Scheduled == 0
	})
	m := p.Metrics()
	if m.PeakActive < 2 || m.PeakActive > 4 || m.Errors != 1 || m.Attempts != m.Decisions+m.Errors+m.NoClaim || m.Attempts < 41 {
		t.Fatalf("unexpected %+v", m)
	}
}
func TestCancellation(t *testing.T) {
	f := fake(10, time.Minute)
	p := NewPool(Config{Workers: 2, Queue: 2, Poll: 5 * time.Millisecond, Timeout: time.Minute}, f)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { p.Run(ctx); close(done) }()
	waitFor(t, time.Second, func() bool { return p.Metrics().Active == 2 })
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("workers did not stop")
	}
	m := p.Metrics()
	if m.Running || m.Active != 0 || m.Scheduled != 0 || m.Decisions != 0 {
		t.Fatalf("shutdown %+v", m)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.pending) != 10 {
		t.Fatal("cancelled jobs lost")
	}
}
func BenchmarkValidateBatch(b *testing.B) {
	inputs := make([]Input, 100)
	for i := range inputs {
		inputs[i] = sample(strings.Repeat("a", 8) + string(rune('A'+i%26)) + string(rune('0'+i/26)))
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if e := ValidateBatch(inputs); e != nil {
			b.Fatal(e)
		}
	}
}
func BenchmarkWorkerPool(b *testing.B) {
	for _, workers := range []int{1, 4, 8} {
		b.Run(string(rune('0'+workers))+"-workers", func(b *testing.B) {
			// Simulated 1ms I/O is deliberately not a database benchmark.
			for i := 0; i < b.N; i++ {
				f := fake(32, time.Millisecond)
				p := NewPool(Config{Workers: workers, Queue: 32, Poll: time.Millisecond, Timeout: time.Second}, f)
				ctx, cancel := context.WithCancel(context.Background())
				done := make(chan struct{})
				go func() { p.Run(ctx); close(done) }()
				for p.Metrics().Decisions != 32 {
					time.Sleep(time.Millisecond)
				}
				cancel()
				<-done
			}
		})
	}
}

type fakeStore struct {
	Store
	err error
}

func (f fakeStore) Submit(_ context.Context, i []Input, _ int) ([]Transaction, error) {
	v := []Transaction{}
	for _, x := range i {
		v = append(v, Transaction{Input: x, Status: Pending})
	}
	return v, f.err
}
func (f fakeStore) Get(context.Context, string) (Transaction, error) { return Transaction{}, f.err }
func (f fakeStore) List(_ context.Context, _ string, l, o int) (Page, error) {
	return Page{Items: []Transaction{}, Limit: l, Offset: o}, f.err
}
func (f fakeStore) Ready(context.Context) error { return f.err }
func TestHTTPContract(t *testing.T) {
	good := "{\"key\":\"test-0001\",\"sku\":\"QA-LOAD\",\"quantity\":1,\"store\":\"S1\"}"
	cases := []struct {
		method, path, body, ctype string
		err                       error
		want                      int
	}{
		{"GET", "/healthz", "", "", nil, 200},
		{"GET", "/readyz", "", "", nil, 503},
		{"POST", "/api/v1/transactions", good, "application/json", nil, 202},
		{"POST", "/api/v1/transactions", good, "application/json", ErrConflict, 409},
		{"POST", "/api/v1/transactions", good, "application/json", ErrBacklog, 429},
		{"POST", "/api/v1/transactions", good, "text/plain", nil, 415},
		{"POST", "/api/v1/transactions", good + " {}", "application/json", nil, 400},
		{"POST", "/api/v1/transactions", `{"unknown":1}`, "application/json", nil, 400},
		{"POST", "/api/v1/transactions/batch", `{"items":[]}`, "application/json", nil, 400},
		{"POST", "/api/v1/transactions/batch", `{"items":[` + good + `]}`, "application/json", nil, 202},
		{"POST", "/api/v1/transactions", `{"key":"` + strings.Repeat("x", 66000) + `"}`, "application/json", nil, 413},
		{"GET", "/api/v1/transactions?status=invalid", "", "", nil, 400},
		{"GET", "/api/v1/transactions?limit=101", "", "", nil, 400},
		{"GET", "/api/v1/transactions", "", "", nil, 200},
		{"GET", "/api/v1/transactions/test-0001", "", "", ErrNotFound, 404},
		{"GET", "/api/v1/transactions/test-0001", "", "", errors.New("private db detail"), 503},
	}
	for _, tc := range cases {
		p := NewPool(Config{Workers: 1, Queue: 1, Poll: time.Second, Timeout: time.Second}, fake(0, 0))
		h := (API{Repo: fakeStore{err: tc.err}, Pool: p, MaxPending: 100}).Handler()
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", tc.ctype)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.want || w.Header().Get("X-Request-ID") == "" || strings.Contains(w.Body.String(), "private db detail") {
			t.Errorf("%s %s => %d want %d: %s", tc.method, tc.path, w.Code, tc.want, w.Body.String())
		}
		if tc.want == 429 && w.Header().Get("Retry-After") == "" {
			t.Error("missing retry-after")
		}
	}
}
