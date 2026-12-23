package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var version = "1.0.0"
var revision = "local"
var skuRE = regexp.MustCompile("^[A-Z0-9][A-Z0-9_-]{2,31}$")
var idRE = regexp.MustCompile("^[a-f0-9]{32}$")

type Product struct {
	SKU        string    `json:"sku"`
	Name       string    `json:"name"`
	Category   string    `json:"category"`
	PriceMinor int64     `json:"price_minor"`
	Stock      int       `json:"stock"`
	Version    int64     `json:"version"`
	UpdatedAt  time.Time `json:"updated_at"`
}
type update struct {
	Stock           *int   `json:"stock"`
	ExpectedVersion *int64 `json:"expected_version"`
}
type server struct {
	db      *pgxpool.Pool
	token   string
	started time.Time
}
type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(code int) { w.code = code; w.ResponseWriter.WriteHeader(code) }
func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func send(w http.ResponseWriter, n int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(n)
	_ = json.NewEncoder(w).Encode(v)
}
func problem(w http.ResponseWriter, n int, msg string) { send(w, n, map[string]string{"error": msg}) }
func rid(s string) string {
	if idRE.MatchString(s) {
		return s
	}
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic("random source unavailable")
	}
	return hex.EncodeToString(b[:])
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	b := http.MaxBytesReader(w, r.Body, 8192)
	defer b.Close()
	d := json.NewDecoder(b)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	if e := d.Decode(new(any)); e != io.EOF {
		return errors.New("one JSON value required")
	}
	return nil
}
func valid(u update) bool {
	return u.Stock != nil && u.ExpectedVersion != nil && *u.Stock >= 0 && *u.Stock <= 1000000 && *u.ExpectedVersion >= 1
}

const fields = "sku,name,category,price_minor,stock,version,updated_at"

func scan(row pgx.Row, p *Product) error {
	return row.Scan(&p.SKU, &p.Name, &p.Category, &p.PriceMinor, &p.Stock, &p.Version, &p.UpdatedAt)
}
func (s server) handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { send(w, 200, map[string]string{"status": "UP"}) })
	m.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		var n int
		if e := s.db.QueryRow(ctx, "SELECT 1 FROM products LIMIT 1").Scan(&n); e != nil {
			problem(w, 503, "database or schema unavailable")
			return
		}
		send(w, 200, map[string]string{"status": "UP", "database": "reachable"})
	})
	m.HandleFunc("GET /api/v1/build", func(w http.ResponseWriter, r *http.Request) {
		stat := s.db.Stat()
		send(w, 200, map[string]any{"version": version, "revision": revision, "os": runtime.GOOS, "architecture": runtime.GOARCH, "go_version": runtime.Version(), "pid": os.Getpid(), "uid": os.Getuid(), "hostname": env("HOSTNAME", "unknown"), "uptime_seconds": int(time.Since(s.started).Seconds()), "db_pool_max": stat.MaxConns(), "db_pool_total": stat.TotalConns()})
	})
	m.HandleFunc("GET /api/v1/catalog", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		rows, e := s.db.Query(ctx, "SELECT "+fields+" FROM products ORDER BY sku")
		if e != nil {
			problem(w, 503, "database unavailable")
			return
		}
		defer rows.Close()
		ps := []Product{}
		for rows.Next() {
			var p Product
			if e = scan(rows, &p); e != nil {
				problem(w, 503, "database read failed")
				return
			}
			ps = append(ps, p)
		}
		if rows.Err() != nil {
			problem(w, 503, "database read failed")
			return
		}
		send(w, 200, ps)
	})
	m.HandleFunc("PATCH /api/v1/products/{sku}/stock", func(w http.ResponseWriter, r *http.Request) {
		sku := strings.ToUpper(strings.TrimSpace(r.PathValue("sku")))
		var u update
		if !skuRE.MatchString(sku) || decode(w, r, &u) != nil || !valid(u) {
			problem(w, 400, "valid SKU, stock 0-1000000 and expected_version >=1 required")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		var p Product
		e := scan(s.db.QueryRow(ctx, "UPDATE products SET stock=$1,version=version+1,updated_at=now() WHERE sku=$2 AND version=$3 RETURNING "+fields, *u.Stock, sku, *u.ExpectedVersion), &p)
		if errors.Is(e, pgx.ErrNoRows) {
			var exists bool
			if e = s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM products WHERE sku=$1)", sku).Scan(&exists); e != nil {
				problem(w, 503, "database unavailable")
				return
			}
			if !exists {
				problem(w, 404, "unknown SKU")
				return
			}
			problem(w, 409, "version conflict; refresh product before retrying")
			return
		}
		if e != nil {
			problem(w, 503, "database write failed or outcome unknown; refresh before retrying")
			return
		}
		send(w, 200, p)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := rid(r.Header.Get("X-Request-ID"))
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		sw := &statusWriter{w, 200}
		defer func() {
			slog.Info("request", "request_id", id, "method", r.Method, "route", r.Pattern, "status", sw.code, "duration_ms", time.Since(start).Milliseconds())
		}()
		if r.URL.Path != "/healthz" && r.URL.Path != "/readyz" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.token)) != 1 {
			problem(sw, 401, "API token required")
			return
		}
		m.ServeHTTP(sw, r)
	})
}
func run(ctx context.Context) error {
	token := os.Getenv("API_TOKEN")
	if len(token) < 16 || strings.ContainsAny(token, " \r\n\t") {
		return fmt.Errorf("API_TOKEN requires 16+ non-whitespace characters")
	}
	if os.Getenv("DATABASE_URL") == "" {
		return fmt.Errorf("DATABASE_URL required")
	}
	cfg, e := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if e != nil {
		return fmt.Errorf("invalid DATABASE_URL")
	}
	cfg.MaxConns = 10
	cfg.ConnConfig.ConnectTimeout = time.Second
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		return e
	}
	defer db.Close()
	srv := http.Server{Addr: env("LISTEN_ADDR", "127.0.0.1:8080"), Handler: (server{db, token, time.Now()}).handler(), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	ec := make(chan error, 1)
	go func() {
		slog.Info("started", "version", version, "revision", revision, "uid", os.Getuid(), "address", srv.Addr)
		ec <- srv.ListenAndServe()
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
		slog.Info("graceful_shutdown", "version", version)
		return srv.Shutdown(c)
	}
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	var e error
	switch {
	case len(os.Args) == 1 || os.Args[1] == "serve":
		e = run(ctx)
	case os.Args[1] == "check":
		h := http.Client{Timeout: 2 * time.Second}
		var r *http.Response
		r, e = h.Get(env("HEALTH_URL", "http://127.0.0.1:8080/readyz"))
		if e == nil {
			r.Body.Close()
			if r.StatusCode != 200 {
				e = fmt.Errorf("unready %d", r.StatusCode)
			}
		}
	default:
		e = fmt.Errorf("usage: retail serve | check")
	}
	if e != nil {
		slog.Error("exit", "error", e.Error())
		os.Exit(1)
	}
}
