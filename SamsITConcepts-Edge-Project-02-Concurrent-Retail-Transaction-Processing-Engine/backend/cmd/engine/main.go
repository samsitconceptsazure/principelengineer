package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samsitconcepts/edge-transactions/internal/engine"
	"log/slog"
	"net"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func env(key, def string) string {
	if s := os.Getenv(key); s != "" {
		return s
	}
	return def
}
func integer(key string, def, min, max int) int {
	s := env(key, strconv.Itoa(def))
	v, e := strconv.Atoi(s)
	if e != nil || v < min || v > max {
		slog.Error("invalid_configuration", "key", key, "range", fmt.Sprintf("%d-%d", min, max))
		os.Exit(1)
	}
	return v
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		slog.Error("DATABASE_URL required")
		os.Exit(1)
	}
	workers := integer("WORKERS", 4, 1, 32)
	queue := integer("QUEUE_CAPACITY", 16, 1, 256)
	maxPending := integer("MAX_PENDING", 1000, 1, 100000)
	cfg, e := pgxpool.ParseConfig(url)
	if e != nil {
		slog.Error("invalid DATABASE_URL")
		os.Exit(1)
	}
	cfg.MaxConns = int32(workers + 8)
	cfg.MinConns = 0
	cfg.ConnConfig.ConnectTimeout = 3 * time.Second
	root := context.Background()
	db, e := pgxpool.NewWithConfig(root, cfg)
	if e != nil {
		slog.Error("db pool failed")
		os.Exit(1)
	}
	defer db.Close()
	repo := engine.Postgres{Pool: db}
	pool := engine.NewPool(engine.Config{Workers: workers, Queue: queue, Poll: time.Duration(integer("POLL_MS", 200, 50, 5000)) * time.Millisecond, Timeout: time.Duration(integer("JOB_TIMEOUT_MS", 5000, 100, 30000)) * time.Millisecond}, repo)
	workerCtx, cancelWorkers := context.WithCancel(root)
	defer cancelWorkers()
	poolDone := make(chan struct{})
	go func() { defer close(poolDone); pool.Run(workerCtx) }()
	server := &http.Server{Addr: env("HTTP_ADDR", "127.0.0.1:8082"), Handler: (engine.API{Repo: repo, Pool: pool, MaxPending: maxPending}).Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	// Profiling is opt-in and loopback-only; it is never proxied by Nginx.
	var profiler *http.Server
	if addr := os.Getenv("PROFILE_ADDR"); addr != "" {
		host, _, e := net.SplitHostPort(addr)
		ip := net.ParseIP(host)
		if e != nil || (host != "localhost" && (ip == nil || !ip.IsLoopback())) {
			slog.Error("PROFILE_ADDR must be loopback")
			os.Exit(1)
		}
		profiler = &http.Server{Addr: addr, Handler: http.DefaultServeMux, ReadHeaderTimeout: 5 * time.Second}
		go func() {
			if e := profiler.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
				slog.Warn("profiler_unavailable")
			}
		}()
	}
	sig, stop := signal.NotifyContext(root, os.Interrupt, syscall.SIGTERM)
	defer stop()
	errc := make(chan error, 1)
	go func() {
		slog.Info("engine_listening", "address", server.Addr, "workers", workers, "queue_capacity", queue)
		errc <- server.ListenAndServe()
	}()
	var exitErr error
	select {
	case <-sig.Done():
	case e := <-errc:
		if !errors.Is(e, http.ErrServerClosed) {
			exitErr = e
		}
	}
	// Stop accepting HTTP first, allow active requests to finish; then cancel workers.
	shutdown, cancel := context.WithTimeout(root, 12*time.Second)
	if e = server.Shutdown(shutdown); e != nil {
		_ = server.Close()
	}
	cancel()
	if profiler != nil {
		_ = profiler.Close()
	}
	cancelWorkers()
	<-poolDone
	slog.Info("engine_stopped", "pending_jobs_preserved", true)
	if exitErr != nil {
		slog.Error("http_server_failed", "error", exitErr.Error())
		os.Exit(1)
	}
}
