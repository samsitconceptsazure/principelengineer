package main

import (
	"context"
	"fmt"
	r "github.com/samsitconcepts/edge-events/internal/retail"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func run(ctx context.Context, role string) error {
	if role == "check" {
		client := http.Client{Timeout: 2 * time.Second}
		res, e := client.Get("http://127.0.0.1:8084/readyz")
		if e != nil {
			return e
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			return fmt.Errorf("not ready")
		}
		return nil
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return fmt.Errorf("DATABASE_URL required")
	}
	s, e := r.Open(ctx, url)
	if e != nil {
		return e
	}
	defer s.DB.Close()
	if role == "api" {
		token := os.Getenv("API_TOKEN")
		if len(token) < 16 || len(token) > 128 || strings.ContainsAny(token, " \t\r\n") {
			return fmt.Errorf("API_TOKEN must be 16–128 non-whitespace characters")
		}
		return r.ServeHTTP(ctx, env("LISTEN_ADDR", "127.0.0.1:8084"), r.API{Store: s, Token: token}.Handler())
	}
	if role != "publisher" && role != "worker" {
		return fmt.Errorf("unknown role %s", role)
	}
	b, e := r.Connect(ctx, env("NATS_URL", "nats://127.0.0.1:4222"))
	if e != nil {
		return e
	}
	defer b.Conn.Close()
	if role == "publisher" {
		return r.RunPublisher(ctx, s, b)
	}
	attempts, e := strconv.ParseUint(env("LAB_TRANSIENT_ATTEMPTS", "2"), 10, 64)
	if e != nil || attempts > 10 {
		return fmt.Errorf("invalid LAB_TRANSIENT_ATTEMPTS")
	}
	max, e := strconv.ParseUint(env("LAB_MAX_ATTEMPTS", "3"), 10, 64)
	if e != nil || max < 1 || max > 10 {
		return fmt.Errorf("invalid LAB_MAX_ATTEMPTS")
	}
	return r.RunWorker(ctx, s, b, r.Faults{TransientSKU: os.Getenv("LAB_TRANSIENT_SKU"), TransientAttempts: attempts, PermanentSKU: os.Getenv("LAB_PERMANENT_SKU"), MaxAttempts: max})
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: retail api|publisher|worker|check")
		os.Exit(2)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	if e := run(ctx, os.Args[1]); e != nil {
		slog.Error("exit", "error", e.Error())
		os.Exit(1)
	}
}
