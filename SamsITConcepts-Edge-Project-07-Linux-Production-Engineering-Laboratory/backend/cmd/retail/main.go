package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type product struct {
	SKU        string `json:"sku"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	PriceMinor int64  `json:"price_minor"`
	Stock      int    `json:"stock"`
}
type server struct {
	db      *pgxpool.Pool
	token   string
	started time.Time
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func problem(w http.ResponseWriter, status int, msg string) {
	send(w, status, map[string]string{"error": msg})
}
func (s server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { send(w, 200, map[string]string{"status": "UP"}) })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		var n int
		if e := s.db.QueryRow(ctx, "SELECT 1 FROM products LIMIT 1").Scan(&n); e != nil {
			problem(w, 503, "database or schema unavailable")
			return
		}
		send(w, 200, map[string]string{"status": "UP", "database": "reachable"})
	})
	mux.HandleFunc("GET /api/v1/catalog", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		rows, e := s.db.Query(ctx, "SELECT sku,name,category,price_minor,stock FROM products ORDER BY sku")
		if e != nil {
			problem(w, 503, "database unavailable")
			return
		}
		defer rows.Close()
		result := []product{}
		for rows.Next() {
			var p product
			if e = rows.Scan(&p.SKU, &p.Name, &p.Category, &p.PriceMinor, &p.Stock); e != nil {
				problem(w, 503, "database read failed")
				return
			}
			result = append(result, p)
		}
		if rows.Err() != nil {
			problem(w, 503, "database read failed")
			return
		}
		send(w, 200, result)
	})
	mux.HandleFunc("GET /api/v1/system", func(w http.ResponseWriter, r *http.Request) { send(w, 200, snapshot(s.started, s.db)) })
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		start := time.Now()
		if r.URL.Path != "/healthz" && r.URL.Path != "/readyz" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.token)) != 1 {
			problem(w, 401, "API token required")
			return
		}
		mux.ServeHTTP(w, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(start).Milliseconds())
	})
}
func run(ctx context.Context) error {
	token := os.Getenv("API_TOKEN")
	if len(token) < 16 || strings.ContainsAny(token, " \r\n\t") {
		return fmt.Errorf("API_TOKEN requires 16+ non-whitespace chars")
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
	srv := http.Server{Addr: env("LISTEN_ADDR", "127.0.0.1:8087"), Handler: (server{db, token, time.Now()}).handler(), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	errc := make(chan error, 1)
	go func() { slog.Info("started", "pid", os.Getpid(), "listen", srv.Addr); errc <- srv.ListenAndServe() }()
	select {
	case e := <-errc:
		if e == http.ErrServerClosed {
			return nil
		}
		return e
	case <-ctx.Done():
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		slog.Info("graceful_shutdown")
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
		var res *http.Response
		res, e = h.Get(env("HEALTH_URL", "http://127.0.0.1:8087/readyz"))
		if e == nil {
			res.Body.Close()
			if res.StatusCode != 200 {
				e = fmt.Errorf("unready: %d", res.StatusCode)
			}
		}
	case os.Args[1] == "load" && len(os.Args) == 4:
		var seconds int
		seconds, e = strconv.Atoi(os.Args[3])
		if e == nil {
			e = load(ctx, os.Args[2], seconds)
		}
	default:
		e = fmt.Errorf("usage: retail serve | check | load cpu|memory|disk 1-30")
	}
	if e != nil {
		slog.Error("exit", "error", e.Error())
		os.Exit(1)
	}
}
func snapshot(start time.Time, db *pgxpool.Pool) map[string]any {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	m := system()
	m["pid"] = os.Getpid()
	m["uptime_seconds"] = int(time.Since(start).Seconds())
	m["goroutines"] = runtime.NumGoroutine()
	m["go_heap_bytes"] = mem.HeapAlloc
	m["go_os"] = runtime.GOOS
	if db != nil {
		st := db.Stat()
		m["db_pool"] = map[string]int32{"max": st.MaxConns(), "total": st.TotalConns(), "acquired": st.AcquiredConns(), "idle": st.IdleConns()}
	}
	return m
}
