package main

import (
	"context"
	"fmt"
	r "github.com/samsitconcepts/edge-resilience/internal/resilience"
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
func require(k string) (string, error) {
	v := os.Getenv(k)
	if len(v) < 16 || len(v) > 128 || strings.ContainsAny(v, " \r\n\t") {
		return "", fmt.Errorf("%s requires 16-128 non-whitespace chars", k)
	}
	return v, nil
}
func ms(k string, d, lo, hi int) (time.Duration, error) {
	v, e := strconv.Atoi(env(k, strconv.Itoa(d)))
	if e != nil || v < lo || v > hi {
		return 0, fmt.Errorf("%s out of range", k)
	}
	return time.Duration(v) * time.Millisecond, nil
}
func run(ctx context.Context, role string) error {
	if role == "check" {
		h := http.Client{Timeout: 2 * time.Second}
		res, e := h.Get(env("HEALTH_URL", "http://127.0.0.1:8088/readyz"))
		if e != nil {
			return e
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			return fmt.Errorf("unready")
		}
		return nil
	}
	token, e := require("INTERNAL_TOKEN")
	if e != nil {
		return e
	}
	lab := os.Getenv("LAB_ENABLED") == "true"
	if role == "gateway" {
		api, e := require("API_TOKEN")
		if e != nil {
			return e
		}
		if api == token {
			return fmt.Errorf("API and internal tokens must differ")
		}
		control := ""
		if lab {
			control, e = require("LAB_TOKEN")
			if e != nil {
				return e
			}
			if control == token || control == api {
				return fmt.Errorf("all tokens must differ")
			}
		}
		cfg := r.DefaultConfig()
		cfg.OpenFor, e = ms("BREAKER_OPEN_MS", 5000, 1000, 60000)
		if e != nil {
			return e
		}
		ttl, e := ms("CACHE_MAX_AGE_MS", 60000, 1000, 300000)
		if e != nil {
			return e
		}
		g := &r.Gateway{Clients: map[string]*r.Client{"catalog": r.NewClient("catalog", env("CATALOG_URL", "http://127.0.0.1:8089"), token, cfg), "inventory": r.NewClient("inventory", env("INVENTORY_URL", "http://127.0.0.1:8090"), token, cfg), "pricing": r.NewClient("pricing", env("PRICING_URL", "http://127.0.0.1:8091"), token, cfg)}, APIToken: api, InternalToken: token, LabToken: control, LabEnabled: lab, CacheTTL: ttl}
		return r.Serve(ctx, env("LISTEN_ADDR", "127.0.0.1:8088"), g.Handler())
	}
	ports := map[string]string{"catalog": "8089", "inventory": "8090", "pricing": "8091"}
	port, ok := ports[role]
	if !ok {
		return fmt.Errorf("invalid role")
	}
	db, e := r.Open(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		return e
	}
	defer db.Close()
	return r.Serve(ctx, env("LISTEN_ADDR", "127.0.0.1:"+port), r.DomainHandler(role, db, token, r.NewFault(), lab))
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: retail gateway|catalog|inventory|pricing|check")
		os.Exit(2)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	if e := run(ctx, os.Args[1]); e != nil {
		slog.Error("exit", "error", e.Error())
		os.Exit(1)
	}
}
