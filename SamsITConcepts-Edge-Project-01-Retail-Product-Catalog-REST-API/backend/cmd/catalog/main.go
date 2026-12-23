package main

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samsitconcepts/edge-catalog/internal/catalog"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		slog.Error("DATABASE_URL is required")
		os.Exit(1)
	}
	config, e := pgxpool.ParseConfig(url)
	if e != nil {
		slog.Error("invalid DATABASE_URL")
		os.Exit(1)
	}
	config.MaxConns = 10
	config.MinConns = 0
	config.ConnConfig.ConnectTimeout = 3 * time.Second
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, e := pgxpool.NewWithConfig(ctx, config)
	if e != nil {
		slog.Error("pool initialization failed")
		os.Exit(1)
	}
	defer pool.Close()
	gin.SetMode(gin.ReleaseMode)
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{Addr: addr, Handler: catalog.Router(catalog.Postgres{Pool: pool}), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	done := make(chan error, 1)
	go func() { slog.Info("catalog listening", "addr", addr); done <- server.ListenAndServe() }()
	select {
	case e = <-done:
		if !errors.Is(e, http.ErrServerClosed) {
			slog.Error("server failed", "error", e.Error())
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if e = server.Shutdown(shutdown); e != nil {
			slog.Error("shutdown error", "error", e.Error())
			_ = server.Close()
		}
	}
}
