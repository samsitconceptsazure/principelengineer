package main

import (
	"context"
	"fmt"
	"github.com/samsitconcepts/edge-saga/internal/saga"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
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
func require(k string) (string, error) {
	v := os.Getenv(k)
	if len(v) < 16 || len(v) > 128 || strings.ContainsAny(v, " \r\n\t") {
		return "", fmt.Errorf("%s requires 16–128 non-whitespace chars", k)
	}
	return v, nil
}
func run(ctx context.Context, role string) error {
	if role == "check" {
		h := http.Client{Timeout: 2 * time.Second}
		r, e := h.Get(env("HEALTH_URL", "http://127.0.0.1:8085/readyz"))
		if e != nil {
			return e
		}
		defer r.Body.Close()
		if r.StatusCode != 200 {
			return fmt.Errorf("unready")
		}
		return nil
	}
	token, e := require("INTERNAL_TOKEN")
	if e != nil {
		return e
	}
	s, e := saga.Open(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		return e
	}
	defer s.DB.Close()
	c := saga.Client{InventoryURL: env("INVENTORY_URL", "http://127.0.0.1:8086"), PaymentURL: env("PAYMENT_URL", "http://127.0.0.1:8087"), Token: token, HTTP: &http.Client{Timeout: 3500 * time.Millisecond}}
	switch role {
	case "api":
		api, e := require("API_TOKEN")
		if e != nil {
			return e
		}
		if api == token {
			return fmt.Errorf("API and internal token must differ")
		}
		return saga.Serve(ctx, env("LISTEN_ADDR", "127.0.0.1:8085"), saga.APIHandler(s, c, api))
	case "inventory":
		return saga.Serve(ctx, env("LISTEN_ADDR", "127.0.0.1:8086"), saga.InventoryHandler(s, token))
	case "payment":
		return saga.Serve(ctx, env("LISTEN_ADDR", "127.0.0.1:8087"), saga.PaymentHandler(s, token))
	case "worker":
		return (saga.Worker{Store: s, Client: c, PauseAfterCharge: os.Getenv("LAB_PAUSE_AFTER_CHARGE") == "true"}).Run(ctx)
	}
	return fmt.Errorf("invalid role")
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: retail api|worker|inventory|payment|check")
		os.Exit(2)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if e := run(ctx, os.Args[1]); e != nil {
		slog.Error("exit", "error", e.Error())
		os.Exit(1)
	}
}
