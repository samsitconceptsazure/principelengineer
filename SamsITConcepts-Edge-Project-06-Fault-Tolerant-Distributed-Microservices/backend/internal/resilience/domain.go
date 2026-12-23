package resilience

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

type FaultConfig struct {
	Mode     string `json:"mode"`
	DelayMS  int    `json:"delay_ms"`
	Failures int    `json:"failures"`
}
type Fault struct {
	mu  sync.Mutex
	cfg FaultConfig
}

func NewFault() *Fault { return &Fault{cfg: FaultConfig{Mode: "normal"}} }
func (f *Fault) Set(c FaultConfig) (FaultConfig, error) {
	switch c.Mode {
	case "normal", "unavailable", "bad_request", "malformed":
		c.DelayMS = 0
		c.Failures = 0
	case "delay":
		if c.DelayMS < 1 || c.DelayMS > 5000 {
			return c, errors.New("delay_ms must be 1-5000")
		}
		c.Failures = 0
	case "flaky":
		if c.Failures < 1 || c.Failures > 20 {
			return c, errors.New("failures must be 1-20")
		}
		c.DelayMS = 0
	default:
		return c, errors.New("unknown mode")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cfg = c
	return c, nil
}
func (f *Fault) Get() FaultConfig { f.mu.Lock(); defer f.mu.Unlock(); return f.cfg }
func (f *Fault) Before(w http.ResponseWriter, r *http.Request) bool {
	f.mu.Lock()
	c := f.cfg
	if c.Mode == "flaky" && c.Failures > 0 {
		f.cfg.Failures--
		if f.cfg.Failures == 0 {
			f.cfg.Mode = "normal"
		}
	}
	f.mu.Unlock()
	switch c.Mode {
	case "unavailable", "flaky":
		problem(w, 503, "injected temporary dependency failure")
		return false
	case "bad_request":
		problem(w, 400, "injected non-retryable response")
		return false
	case "malformed":
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("{invalid"))
		return false
	case "delay":
		select {
		case <-r.Context().Done():
			return false
		case <-time.After(time.Duration(c.DelayMS) * time.Millisecond):
		}
	}
	return true
}
func DomainHandler(role string, db *pgxpool.Pool, token string, f *Fault, labEnabled bool) http.Handler {
	m := http.NewServeMux()
	table := map[string]string{"catalog": "products", "inventory": "stock", "pricing": "prices"}[role]
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { out(w, 200, map[string]string{"status": "UP"}) })
	m.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		var ready bool
		ctx, cancel := context.WithTimeout(r.Context(), 1200*time.Millisecond)
		defer cancel()
		if e := db.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", "public."+table).Scan(&ready); e != nil || !ready {
			problem(w, 503, "database unavailable")
			return
		}
		out(w, 200, map[string]string{"status": "UP"})
	})
	m.HandleFunc("GET /internal/data", func(w http.ResponseWriter, r *http.Request) {
		if !f.Before(w, r) {
			return
		}
		ctx := r.Context()
		switch role {
		case "catalog":
			rows, e := db.Query(ctx, "SELECT sku,name,category,active FROM products ORDER BY sku")
			if e != nil {
				problem(w, 503, "catalog database unavailable")
				return
			}
			defer rows.Close()
			a := []Product{}
			for rows.Next() {
				var x Product
				if e = rows.Scan(&x.SKU, &x.Name, &x.Category, &x.Active); e != nil {
					problem(w, 503, "catalog read failed")
					return
				}
				a = append(a, x)
			}
			if rows.Err() != nil {
				problem(w, 503, "catalog read failed")
				return
			}
			out(w, 200, a)
		case "inventory":
			rows, e := db.Query(ctx, "SELECT sku,available FROM stock ORDER BY sku")
			if e != nil {
				problem(w, 503, "inventory database unavailable")
				return
			}
			defer rows.Close()
			a := []Stock{}
			for rows.Next() {
				var x Stock
				if e = rows.Scan(&x.SKU, &x.Available); e != nil {
					problem(w, 503, "inventory read failed")
					return
				}
				a = append(a, x)
			}
			if rows.Err() != nil {
				problem(w, 503, "inventory read failed")
				return
			}
			out(w, 200, a)
		case "pricing":
			rows, e := db.Query(ctx, "SELECT sku,price_minor,currency FROM prices ORDER BY sku")
			if e != nil {
				problem(w, 503, "pricing database unavailable")
				return
			}
			defer rows.Close()
			a := []Price{}
			for rows.Next() {
				var x Price
				if e = rows.Scan(&x.SKU, &x.Minor, &x.Currency); e != nil {
					problem(w, 503, "pricing read failed")
					return
				}
				a = append(a, x)
			}
			if rows.Err() != nil {
				problem(w, 503, "pricing read failed")
				return
			}
			out(w, 200, a)
		default:
			problem(w, 500, "invalid role")
		}
	})
	m.HandleFunc("GET /lab/fault", func(w http.ResponseWriter, r *http.Request) {
		if !labEnabled {
			problem(w, 404, "lab controls disabled")
			return
		}
		out(w, 200, f.Get())
	})
	m.HandleFunc("POST /lab/fault", func(w http.ResponseWriter, r *http.Request) {
		if !labEnabled {
			problem(w, 404, "lab controls disabled")
			return
		}
		var x FaultConfig
		if e := Decode(w, r, &x); e != nil {
			problem(w, 400, "invalid fault JSON")
			return
		}
		v, e := f.Set(x)
		if e != nil {
			problem(w, 400, e.Error())
			return
		}
		slog.Warn("lab_fault_configured", "service", role, "mode", v.Mode, "delay_ms", v.DelayMS, "failures", v.Failures)
		out(w, 200, v)
	})
	return Wrap(m, token, 6*time.Second)
}
