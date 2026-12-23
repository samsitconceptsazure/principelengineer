package retail

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type API struct {
	Store Store
	Token string
}

func jsonOut(w http.ResponseWriter, n int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(n)
	_ = json.NewEncoder(w).Encode(v)
}
func problem(w http.ResponseWriter, e error) {
	code := 503
	msg := "database unavailable; retry with same key"
	switch {
	case errors.Is(e, ErrInvalid):
		code = 400
		msg = e.Error()
	case errors.Is(e, ErrConflict):
		code = 409
		msg = e.Error()
	case errors.Is(e, ErrNotFound):
		code = 404
		msg = e.Error()
	}
	jsonOut(w, code, map[string]string{"error": msg})
}
func result(w http.ResponseWriter, n int, v any, e error) {
	if e != nil {
		problem(w, e)
		return
	}
	jsonOut(w, n, v)
}

type rec struct {
	http.ResponseWriter
	status int
}

func (r *rec) WriteHeader(n int) { r.status = n; r.ResponseWriter.WriteHeader(n) }
func (a API) Handler() http.Handler {
	m := http.NewServeMux()
	s := a.Store
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, map[string]string{"status": "UP"}) })
	m.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if e := s.Ready(r.Context()); e != nil {
			jsonOut(w, 503, map[string]string{"database": "DOWN"})
			return
		}
		jsonOut(w, 200, map[string]string{"database": "UP", "acceptance": "ready"})
	})
	m.HandleFunc("GET /api/v1/products", func(w http.ResponseWriter, r *http.Request) { v, e := s.Products(r.Context()); result(w, 200, v, e) })
	m.HandleFunc("GET /api/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.Orders(r.Context(), r.URL.Query().Get("status"))
		result(w, 200, v, e)
	})
	m.HandleFunc("GET /api/v1/orders/{key}", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.Get(r.Context(), r.PathValue("key"))
		result(w, 200, v, e)
	})
	m.HandleFunc("POST /api/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		body := http.MaxBytesReader(w, r.Body, 16384)
		defer body.Close()
		d := json.NewDecoder(body)
		d.DisallowUnknownFields()
		var i Intent
		if e := d.Decode(&i); e != nil {
			problem(w, ErrInvalid)
			return
		}
		if e := d.Decode(new(any)); e != io.EOF {
			problem(w, ErrInvalid)
			return
		}
		v, e := s.Create(r.Context(), i, w.Header().Get("X-Request-ID"))
		if e == nil {
			w.Header().Set("Location", "/api/v1/orders/"+v.OrderKey)
		}
		n := 202
		if v.Status != "" && v.Status != "queued" {
			n = 200
		}
		result(w, n, v, e)
	})
	m.HandleFunc("POST /api/v1/orders/{key}/replay", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.Replay(r.Context(), r.PathValue("key"), w.Header().Get("X-Request-ID"))
		result(w, 202, v, e)
	})
	m.HandleFunc("GET /api/v1/events", func(w http.ResponseWriter, r *http.Request) { v, e := s.Events(r.Context()); result(w, 200, v, e) })
	m.HandleFunc("GET /api/v1/dead-letters", func(w http.ResponseWriter, r *http.Request) { v, e := s.Dead(r.Context()); result(w, 200, v, e) })
	m.HandleFunc("GET /api/v1/overview", func(w http.ResponseWriter, r *http.Request) { v, e := s.Overview(r.Context()); result(w, 200, v, e) })
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		r = r.WithContext(ctx)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Request-ID", RequestID(r.Header.Get("X-Request-ID")))
		rw := &rec{w, 200}
		start := time.Now()
		defer func() {
			slog.Info("http_request", "request_id", w.Header().Get("X-Request-ID"), "method", r.Method, "route", r.Pattern, "status", rw.status, "duration_ms", time.Since(start).Milliseconds())
		}()
		if r.URL.Path != "/healthz" && r.URL.Path != "/readyz" && !EqualToken(r.Header.Get("Authorization"), a.Token) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			jsonOut(rw, 401, map[string]string{"error": "missing or invalid bearer token"})
			return
		}
		m.ServeHTTP(rw, r)
	})
}
func ServeHTTP(ctx context.Context, addr string, h http.Handler) error {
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
		c, cancel := context.WithTimeout(context.Background(), 7*time.Second)
		defer cancel()
		return s.Shutdown(c)
	}
}
