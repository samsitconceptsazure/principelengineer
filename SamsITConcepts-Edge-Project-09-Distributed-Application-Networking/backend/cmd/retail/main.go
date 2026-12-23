package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type Product struct {
	SKU        string `json:"sku"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	PriceMinor int64  `json:"price_minor"`
	Stock      int    `json:"stock"`
}
type Payload struct {
	Items    []Product `json:"items"`
	ServedBy string    `json:"served_by"`
}
type Attempt struct {
	Target    string `json:"target"`
	Status    int    `json:"status"`
	Error     string `json:"error,omitempty"`
	ElapsedMS int64  `json:"elapsed_ms"`
}
type Result struct {
	Items    []Product `json:"items"`
	ServedBy string    `json:"served_by"`
	Attempts []Attempt `json:"attempts"`
	Error    string    `json:"error,omitempty"`
}
type Target struct {
	Name string
	URL  *url.URL
}
type Probe struct {
	Target     string   `json:"target"`
	Addresses  []string `json:"addresses"`
	DNSMS      int64    `json:"dns_ms"`
	TCPMS      int64    `json:"tcp_ms"`
	TLSMS      int64    `json:"tls_ms"`
	HTTPMS     int64    `json:"http_ms"`
	TLSVersion string   `json:"tls_version,omitempty"`
	HTTPStatus int      `json:"http_status"`
	Stage      string   `json:"stage"`
	Error      string   `json:"error,omitempty"`
}
type gateway struct {
	targets                 []Target
	client                  *http.Client
	roots                   *x509.CertPool
	apiToken, internalToken string
	next                    atomic.Uint64
}
type catalog struct {
	db              *pgxpool.Pool
	instance, token string
}

var idRE = regexp.MustCompile("^[a-f0-9]{32}$")

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func mustToken(k string) (string, error) {
	v := os.Getenv(k)
	if len(v) < 16 || strings.ContainsAny(v, " \r\n\t") {
		return "", fmt.Errorf("%s must contain at least 16 non-whitespace characters", k)
	}
	return v, nil
}
func jsonOut(w http.ResponseWriter, n int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(n)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, n int, msg string) { jsonOut(w, n, map[string]string{"error": msg}) }
func requestID(s string) string {
	if idRE.MatchString(s) {
		return s
	}
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}
func auth(r *http.Request, token string) bool {
	return subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) == 1
}

type responseWriter struct {
	http.ResponseWriter
	code int
}

func (w *responseWriter) WriteHeader(n int) { w.code = n; w.ResponseWriter.WriteHeader(n) }
func middleware(m *http.ServeMux, token, role string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := requestID(r.Header.Get("X-Request-ID"))
		r.Header.Set("X-Request-ID", id)
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		sw := &responseWriter{w, 200}
		defer func() {
			slog.Info("http_request", "role", role, "request_id", id, "route", r.Pattern, "method", r.Method, "status", sw.code, "elapsed_ms", time.Since(start).Milliseconds())
		}()
		if r.URL.Path != "/healthz" && r.URL.Path != "/readyz" && !auth(r, token) {
			fail(sw, 401, "token required")
			return
		}
		m.ServeHTTP(sw, r)
	})
}
func (c catalog) handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, 200, map[string]string{"status": "UP", "instance": c.instance})
	})
	m.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
		defer cancel()
		var n int
		if e := c.db.QueryRow(ctx, "SELECT 1 FROM products LIMIT 1").Scan(&n); e != nil {
			fail(w, 503, "database unavailable")
			return
		}
		jsonOut(w, 200, map[string]string{"status": "UP", "instance": c.instance})
	})
	m.HandleFunc("GET /internal/catalog", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 550*time.Millisecond)
		defer cancel()
		rows, e := c.db.Query(ctx, "SELECT sku,name,category,price_minor,stock FROM products ORDER BY sku")
		if e != nil {
			fail(w, 503, "database unavailable")
			return
		}
		defer rows.Close()
		items := []Product{}
		for rows.Next() {
			var p Product
			if e = rows.Scan(&p.SKU, &p.Name, &p.Category, &p.PriceMinor, &p.Stock); e != nil {
				fail(w, 503, "database read failed")
				return
			}
			items = append(items, p)
		}
		if rows.Err() != nil {
			fail(w, 503, "database read failed")
			return
		}
		jsonOut(w, 200, Payload{items, c.instance})
	})
	return middleware(m, c.token, c.instance)
}
func readTargets() ([]Target, error) {
	ts := []Target{}
	for _, n := range []string{"a", "b"} {
		raw := env("CATALOG_"+strings.ToUpper(n)+"_URL", "https://catalog-"+n+":8443")
		u, e := url.Parse(raw)
		if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.Port() == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
			return nil, fmt.Errorf("invalid catalog %s URL: use https://host:port", n)
		}
		ts = append(ts, Target{"catalog-" + n, u})
	}
	return ts, nil
}
func rootsFromFile(path string) (*x509.CertPool, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	p := x509.NewCertPool()
	if !p.AppendCertsFromPEM(b) {
		return nil, fmt.Errorf("CA PEM invalid")
	}
	return p, nil
}
func newClient(roots *x509.CertPool) *http.Client {
	return &http.Client{Transport: &http.Transport{DialContext: (&net.Dialer{Timeout: 350 * time.Millisecond, KeepAlive: 30 * time.Second}).DialContext, TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}, TLSHandshakeTimeout: 450 * time.Millisecond, ResponseHeaderTimeout: 650 * time.Millisecond, MaxIdleConns: 16, MaxIdleConnsPerHost: 4, MaxConnsPerHost: 12, IdleConnTimeout: 30 * time.Second}, Timeout: 900 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
func (g *gateway) call(ctx context.Context, t Target, path, id string) (*http.Response, Attempt) {
	start := time.Now()
	a := Attempt{Target: t.Name}
	req, e := http.NewRequestWithContext(ctx, "GET", t.URL.String()+path, nil)
	if e != nil {
		a.Error = "request setup"
		return nil, a
	}
	req.Header.Set("Authorization", "Bearer "+g.internalToken)
	req.Header.Set("X-Request-ID", id)
	res, e := g.client.Do(req)
	a.ElapsedMS = time.Since(start).Milliseconds()
	if e != nil {
		a.Error = classify(e)
		return nil, a
	}
	a.Status = res.StatusCode
	return res, a
}
func classify(e error) string {
	var dns *net.DNSError
	var ne net.Error
	var certErr x509.HostnameError
	var unknown x509.UnknownAuthorityError
	switch {
	case errors.As(e, &dns):
		return "dns resolution"
	case errors.As(e, &certErr), errors.As(e, &unknown):
		return "tls verification"
	case errors.As(e, &ne) && ne.Timeout():
		return "timeout"
	case strings.Contains(strings.ToLower(e.Error()), "tls") || strings.Contains(e.Error(), "certificate"):
		return "tls handshake/verification"
	case strings.Contains(strings.ToLower(e.Error()), "refused"):
		return "tcp refused"
	default:
		return "transport error"
	}
}
func (g *gateway) fetch(ctx context.Context, id string) (Result, int) {
	r := Result{Items: []Product{}, Attempts: []Attempt{}}
	start := int((g.next.Add(1) - 1) % uint64(len(g.targets)))
	for i := 0; i < len(g.targets); i++ {
		t := g.targets[(start+i)%len(g.targets)]
		res, a := g.call(ctx, t, "/internal/catalog", id)
		if res != nil {
			if res.StatusCode == 200 {
				var p Payload
				d := json.NewDecoder(io.LimitReader(res.Body, 1<<20))
				err := d.Decode(&p)
				res.Body.Close()
				if err == nil && p.Items != nil && p.ServedBy == t.Name {
					r.Items = p.Items
					r.ServedBy = p.ServedBy
					r.Attempts = append(r.Attempts, a)
					return r, 200
				}
				a.Error = "invalid upstream payload"
			} else {
				res.Body.Close()
				a.Error = "upstream http"
				r.Attempts = append(r.Attempts, a)
				if res.StatusCode != 502 && res.StatusCode != 503 && res.StatusCode != 504 {
					r.Error = "upstream rejected request"
					return r, 502
				}
				continue
			}
		}
		r.Attempts = append(r.Attempts, a)
		if ctx.Err() != nil {
			break
		}
	}
	r.Error = "no catalog replica available"
	return r, 503
}
func (g *gateway) ready(ctx context.Context, id string) bool {
	for _, t := range g.targets {
		r, _ := g.call(ctx, t, "/readyz", id)
		if r != nil {
			r.Body.Close()
			if r.StatusCode == 200 {
				return true
			}
		}
	}
	return false
}
func (g *gateway) probe(ctx context.Context, t Target, id string) Probe {
	p := Probe{Target: t.Name, Addresses: []string{}, DNSMS: -1, TCPMS: -1, TLSMS: -1, HTTPMS: -1, Stage: "dns"}
	stamp := time.Now()
	dctx, dc := context.WithTimeout(ctx, 400*time.Millisecond)
	ips, e := net.DefaultResolver.LookupHost(dctx, t.URL.Hostname())
	dc()
	p.DNSMS = time.Since(stamp).Milliseconds()
	if e != nil || len(ips) == 0 {
		p.Error = "dns resolution"
		return p
	}
	p.Addresses = ips
	p.Stage = "tcp"
	stamp = time.Now()
	d := net.Dialer{Timeout: 400 * time.Millisecond}
	tcpCtx, tcpCancel := context.WithTimeout(ctx, 400*time.Millisecond)
	conn, e := d.DialContext(tcpCtx, "tcp", net.JoinHostPort(t.URL.Hostname(), t.URL.Port()))
	tcpCancel()
	p.TCPMS = time.Since(stamp).Milliseconds()
	if e != nil {
		p.Error = classify(e)
		return p
	}
	defer conn.Close()
	p.Stage = "tls"
	stamp = time.Now()
	tc := tls.Client(conn, &tls.Config{RootCAs: g.roots, ServerName: t.URL.Hostname(), MinVersion: tls.VersionTLS12})
	hctx, hc := context.WithTimeout(ctx, 450*time.Millisecond)
	e = tc.HandshakeContext(hctx)
	hc()
	p.TLSMS = time.Since(stamp).Milliseconds()
	if e != nil {
		p.Error = classify(e)
		return p
	}
	p.TLSVersion = tls.VersionName(tc.ConnectionState().Version)
	conn.Close()
	p.Stage = "http"
	res, a := g.call(ctx, t, "/readyz", id)
	p.HTTPMS = a.ElapsedMS
	p.HTTPStatus = a.Status
	if res == nil {
		p.Error = a.Error
		return p
	}
	res.Body.Close()
	if a.Status != 200 {
		p.Error = "readiness returned non-200"
		return p
	}
	p.Stage = "ready"
	return p
}
func (g *gateway) handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, map[string]string{"status": "UP"}) })
	m.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2100*time.Millisecond)
		defer cancel()
		if !g.ready(ctx, r.Header.Get("X-Request-ID")) {
			fail(w, 503, "no ready catalog")
			return
		}
		jsonOut(w, 200, map[string]string{"status": "UP"})
	})
	m.HandleFunc("GET /api/v1/catalog", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2100*time.Millisecond)
		defer cancel()
		data, code := g.fetch(ctx, r.Header.Get("X-Request-ID"))
		if data.ServedBy != "" {
			w.Header().Set("X-Served-By", data.ServedBy)
		}
		jsonOut(w, code, data)
	})
	m.HandleFunc("GET /api/v1/network", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2300*time.Millisecond)
		defer cancel()
		p := make([]Probe, len(g.targets))
		var wg sync.WaitGroup
		for i, t := range g.targets {
			wg.Add(1)
			go func(i int, t Target) { defer wg.Done(); p[i] = g.probe(ctx, t, r.Header.Get("X-Request-ID")) }(i, t)
		}
		wg.Wait()
		jsonOut(w, 200, map[string]any{"probes": p, "scope": "fixed catalog targets from gateway; TCP/TLS probes separate from HTTP readiness"})
	})
	return middleware(m, g.apiToken, "gateway")
}
func serve(ctx context.Context, h http.Handler, addr, cert, key string) error {
	s := http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
	ec := make(chan error, 1)
	go func() {
		slog.Info("started", "address", addr, "tls", cert != "")
		if cert != "" {
			ec <- s.ListenAndServeTLS(cert, key)
		} else {
			ec <- s.ListenAndServe()
		}
	}()
	select {
	case e := <-ec:
		if e == http.ErrServerClosed {
			return nil
		}
		return e
	case <-ctx.Done():
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		slog.Info("graceful_shutdown", "address", addr)
		return s.Shutdown(c)
	}
}
func run(ctx context.Context, mode string) error {
	internal, e := mustToken("INTERNAL_TOKEN")
	if e != nil {
		return e
	}
	switch mode {
	case "catalog":
		cert, key := os.Getenv("TLS_CERT"), os.Getenv("TLS_KEY")
		if cert == "" || key == "" {
			return fmt.Errorf("TLS_CERT and TLS_KEY required")
		}
		cfg, e := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
		if e != nil || os.Getenv("DATABASE_URL") == "" {
			return fmt.Errorf("invalid DATABASE_URL")
		}
		cfg.MaxConns = 6
		cfg.ConnConfig.ConnectTimeout = time.Second
		db, e := pgxpool.NewWithConfig(ctx, cfg)
		if e != nil {
			return e
		}
		defer db.Close()
		return serve(ctx, catalog{db, env("INSTANCE", "catalog-a"), internal}.handler(), env("LISTEN_ADDR", "127.0.0.1:8443"), cert, key)
	case "gateway":
		token, e := mustToken("API_TOKEN")
		if e != nil {
			return e
		}
		ts, e := readTargets()
		if e != nil {
			return e
		}
		roots, e := rootsFromFile(os.Getenv("CA_FILE"))
		if e != nil {
			return e
		}
		g := gateway{targets: ts, client: newClient(roots), roots: roots, apiToken: token, internalToken: internal}
		return serve(ctx, g.handler(), env("LISTEN_ADDR", "127.0.0.1:8080"), "", "")
	default:
		return fmt.Errorf("mode must be gateway or catalog")
	}
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	if len(os.Args) != 2 {
		slog.Error("usage: retail gateway|catalog|check")
		os.Exit(1)
	}
	var e error
	if os.Args[1] == "check" {
		var c *http.Client
		if p := os.Getenv("CA_FILE"); p != "" {
			var roots *x509.CertPool
			roots, e = rootsFromFile(p)
			if e == nil {
				c = newClient(roots)
				c.Timeout = 2500 * time.Millisecond
			}
		} else {
			c = &http.Client{Timeout: 2 * time.Second}
		}
		if e == nil {
			clientURL := env("HEALTH_URL", "http://127.0.0.1:8080/readyz")
			var res *http.Response
			res, e = c.Get(clientURL)
			if e == nil {
				res.Body.Close()
				if res.StatusCode != 200 {
					e = fmt.Errorf("unready: %d", res.StatusCode)
				}
			}
		}
	} else {
		e = run(ctx, os.Args[1])
	}
	if e != nil {
		slog.Error("exit", "error", e.Error())
		os.Exit(1)
	}
}
