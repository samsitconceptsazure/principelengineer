package resilience

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var SKURegex = regexp.MustCompile("^[A-Z0-9][A-Z0-9_-]{2,31}$")
var idRegex = regexp.MustCompile("^[a-f0-9]{32}$")

func ID() string {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic("random source unavailable")
	}
	return hex.EncodeToString(b[:])
}
func RequestID(v string) string {
	if idRegex.MatchString(v) {
		return v
	}
	return ID()
}
func TokenOK(h, t string) bool {
	return t != "" && subtle.ConstantTimeCompare([]byte(h), []byte("Bearer "+t)) == 1
}
func SecretOK(v, t string) bool {
	return t != "" && subtle.ConstantTimeCompare([]byte(v), []byte(t)) == 1
}

type Product struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Active   bool   `json:"active"`
}
type Stock struct {
	SKU       string `json:"sku"`
	Available int32  `json:"available"`
}
type Price struct {
	SKU      string `json:"sku"`
	Minor    int64  `json:"price_minor"`
	Currency string `json:"currency"`
}
type Item struct {
	Product
	Available       *int32  `json:"available"`
	PriceMinor      *int64  `json:"price_minor"`
	Currency        *string `json:"currency"`
	InventorySource string  `json:"inventory_source"`
	PriceSource     string  `json:"price_source"`
}
type Dependency struct {
	Source string `json:"source"`
	AgeMS  *int64 `json:"age_ms"`
	Error  string `json:"error,omitempty"`
}
type CatalogResponse struct {
	Items        []Item                `json:"items"`
	Dependencies map[string]Dependency `json:"dependencies"`
	Degraded     bool                  `json:"degraded"`
	Error        string                `json:"error,omitempty"`
}
type QuoteRequest struct {
	SKU      string `json:"sku"`
	Quantity int32  `json:"quantity"`
}

func (q QuoteRequest) Normalize() (QuoteRequest, error) {
	q.SKU = strings.ToUpper(strings.TrimSpace(q.SKU))
	if !SKURegex.MatchString(q.SKU) || q.Quantity < 1 || q.Quantity > 1000 {
		return q, errors.New("SKU 3-32 ASCII and quantity 1-1000 required")
	}
	return q, nil
}

type Quote struct {
	SKU          string                `json:"sku"`
	Quantity     int32                 `json:"quantity"`
	Eligible     bool                  `json:"eligible"`
	Reason       string                `json:"reason"`
	TotalMinor   *int64                `json:"total_minor"`
	Currency     *string               `json:"currency"`
	Dependencies map[string]Dependency `json:"dependencies"`
}

func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	if url == "" {
		return nil, errors.New("DATABASE_URL required")
	}
	cfg, e := pgxpool.ParseConfig(url)
	if e != nil {
		return nil, errors.New("invalid DATABASE_URL")
	}
	cfg.MaxConns = 12
	cfg.ConnConfig.ConnectTimeout = 2 * time.Second
	return pgxpool.NewWithConfig(ctx, cfg)
}
func out(w http.ResponseWriter, n int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(n)
	_ = json.NewEncoder(w).Encode(v)
}
func problem(w http.ResponseWriter, n int, msg string) { out(w, n, map[string]string{"error": msg}) }
func Decode(w http.ResponseWriter, r *http.Request, v any) error {
	b := http.MaxBytesReader(w, r.Body, 16384)
	defer b.Close()
	d := json.NewDecoder(b)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	if e := d.Decode(new(any)); e != io.EOF {
		return errors.New("expected one JSON object")
	}
	return nil
}

type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(n int) { r.status = n; r.ResponseWriter.WriteHeader(n) }
func Wrap(m *http.ServeMux, token string, deadline time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), deadline)
		defer cancel()
		r = r.WithContext(ctx)
		rid := RequestID(r.Header.Get("X-Request-ID"))
		w.Header().Set("X-Request-ID", rid)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		rw := &recorder{w, 200}
		start := time.Now()
		defer func() {
			slog.Info("http_request", "request_id", rid, "method", r.Method, "route", r.Pattern, "status", rw.status, "duration_ms", time.Since(start).Milliseconds())
		}()
		if r.URL.Path != "/healthz" && r.URL.Path != "/readyz" && !TokenOK(r.Header.Get("Authorization"), token) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			problem(rw, 401, "missing or invalid bearer token")
			return
		}
		m.ServeHTTP(rw, r)
	})
}
func Serve(ctx context.Context, addr string, h http.Handler) error {
	s := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	ec := make(chan error, 1)
	go func() { ec <- s.ListenAndServe() }()
	select {
	case e := <-ec:
		if e == http.ErrServerClosed {
			return nil
		}
		return e
	case <-ctx.Done():
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.Shutdown(c)
	}
}
