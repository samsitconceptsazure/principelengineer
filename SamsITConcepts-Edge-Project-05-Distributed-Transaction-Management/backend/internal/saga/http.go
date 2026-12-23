package saga

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"
)

func jsonOut(w http.ResponseWriter, n int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(n)
	_ = json.NewEncoder(w).Encode(v)
}
func problem(w http.ResponseWriter, e error) {
	n, msg := 503, "dependency or database unavailable; retry same key"
	switch {
	case errors.Is(e, ErrInvalid):
		n, msg = 400, e.Error()
	case errors.Is(e, ErrConflict):
		n, msg = 409, e.Error()
	case errors.Is(e, ErrNotFound):
		n, msg = 404, e.Error()
	}
	jsonOut(w, n, map[string]string{"error": msg})
}
func result(w http.ResponseWriter, n int, v any, e error) {
	if e != nil {
		problem(w, e)
		return
	}
	jsonOut(w, n, v)
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	b := http.MaxBytesReader(w, r.Body, 16384)
	defer b.Close()
	d := json.NewDecoder(b)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return ErrInvalid
	}
	if e := d.Decode(new(any)); e != io.EOF {
		return ErrInvalid
	}
	return nil
}

type recorder struct {
	http.ResponseWriter
	status int
}

func (w *recorder) WriteHeader(n int) { w.status = n; w.ResponseWriter.WriteHeader(n) }
func wrap(m *http.ServeMux, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		r = r.WithContext(ctx)
		rid := RequestID(r.Header.Get("X-Request-ID"))
		w.Header().Set("X-Request-ID", rid)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		rw := &recorder{w, 200}
		start := time.Now()
		defer func() {
			slog.Info("http_request", "request_id", rid, "method", r.Method, "route", r.Pattern, "status", rw.status, "duration_ms", time.Since(start).Milliseconds())
		}()
		if r.URL.Path != "/healthz" && r.URL.Path != "/readyz" && !TokenOK(r.Header.Get("Authorization"), token) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			jsonOut(rw, 401, map[string]string{"error": "missing or invalid bearer token"})
			return
		}
		m.ServeHTTP(rw, r)
	})
}
func health(m *http.ServeMux, s Store, table string) {
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, map[string]string{"status": "UP"}) })
	m.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if e := s.Ready(r.Context(), table); e != nil {
			jsonOut(w, 503, map[string]string{"database": "DOWN"})
			return
		}
		jsonOut(w, 200, map[string]string{"database": "UP"})
	})
}
func InventoryHandler(s Store, token string) http.Handler {
	m := http.NewServeMux()
	health(m, s, "public.products")
	m.HandleFunc("GET /internal/products", func(w http.ResponseWriter, r *http.Request) { v, e := s.Products(r.Context()); result(w, 200, v, e) })
	m.HandleFunc("GET /internal/reservations/{key}", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.Reservation(r.Context(), r.PathValue("key"))
		result(w, 200, v, e)
	})
	m.HandleFunc("POST /internal/reservations", func(w http.ResponseWriter, r *http.Request) {
		var i Intent
		if e := decode(w, r, &i); e != nil {
			problem(w, e)
			return
		}
		v, e := s.Reserve(r.Context(), i)
		result(w, 200, v, e)
	})
	m.HandleFunc("POST /internal/reservations/{key}/{action}", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.FinishReservation(r.Context(), r.PathValue("key"), r.PathValue("action"))
		result(w, 200, v, e)
	})
	return wrap(m, token)
}
func PaymentHandler(s Store, token string) http.Handler {
	m := http.NewServeMux()
	health(m, s, "public.payments")
	m.HandleFunc("GET /internal/payments/{key}", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.Payment(r.Context(), r.PathValue("key"))
		result(w, 200, v, e)
	})
	m.HandleFunc("POST /internal/payments", func(w http.ResponseWriter, r *http.Request) {
		var i ChargeRequest
		if e := decode(w, r, &i); e != nil {
			problem(w, e)
			return
		}
		v, e := s.Charge(r.Context(), i)
		result(w, 200, v, e)
	})
	m.HandleFunc("POST /internal/payments/{key}/refund", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.Refund(r.Context(), r.PathValue("key"))
		result(w, 200, v, e)
	})
	return wrap(m, token)
}

type Details struct {
	Order           Saga         `json:"order"`
	History         []History    `json:"history"`
	Reservation     *Reservation `json:"reservation"`
	Payment         *Payment     `json:"payment"`
	InventoryStatus string       `json:"inventory_status"`
	PaymentStatus   string       `json:"payment_status"`
}

func APIHandler(s Store, c Client, token string) http.Handler {
	m := http.NewServeMux()
	health(m, s, "public.sagas")
	m.HandleFunc("GET /api/v1/products", func(w http.ResponseWriter, r *http.Request) {
		v, e := c.Products(r.Context(), w.Header().Get("X-Request-ID"))
		result(w, 200, v, e)
	})
	m.HandleFunc("GET /api/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.List(r.Context(), r.URL.Query().Get("state"))
		result(w, 200, v, e)
	})
	m.HandleFunc("GET /api/v1/orders/{key}", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.Get(r.Context(), r.PathValue("key"))
		result(w, 200, v, e)
	})
	m.HandleFunc("GET /api/v1/orders/{key}/details", func(w http.ResponseWriter, r *http.Request) {
		o, e := s.Get(r.Context(), r.PathValue("key"))
		if e != nil {
			problem(w, e)
			return
		}
		h, e := s.History(r.Context(), o.OrderKey)
		if e != nil {
			problem(w, e)
			return
		}
		d := Details{Order: o, History: h, InventoryStatus: "unavailable", PaymentStatus: "unavailable"}
		type invResult struct {
			v Reservation
			e error
		}
		type payResult struct {
			v Payment
			e error
		}
		ic := make(chan invResult, 1)
		pc := make(chan payResult, 1)
		go func() { v, e := c.Reservation(r.Context(), o.OrderKey, o.RequestID); ic <- invResult{v, e} }()
		go func() { v, e := c.Payment(r.Context(), o.OrderKey, o.RequestID); pc <- payResult{v, e} }()
		i, p := <-ic, <-pc
		var re RemoteError
		if i.e == nil {
			d.Reservation = &i.v
			d.InventoryStatus = "available"
		} else if errors.As(i.e, &re) && re.Code == 404 {
			d.InventoryStatus = "absent"
		}
		if p.e == nil {
			d.Payment = &p.v
			d.PaymentStatus = "available"
		} else if errors.As(p.e, &re) && re.Code == 404 {
			d.PaymentStatus = "absent"
		}
		jsonOut(w, 200, d)
	})
	m.HandleFunc("POST /api/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		var i Intent
		if e := decode(w, r, &i); e != nil {
			problem(w, e)
			return
		}
		v, e := s.Create(r.Context(), i, w.Header().Get("X-Request-ID"))
		n := 202
		if v.Terminal() {
			n = 200
		}
		if e == nil {
			w.Header().Set("Location", "/api/v1/orders/"+v.OrderKey)
		}
		result(w, n, v, e)
	})
	m.HandleFunc("GET /api/v1/overview", func(w http.ResponseWriter, r *http.Request) { v, e := s.Overview(r.Context()); result(w, 200, v, e) })
	return wrap(m, token)
}
func Serve(ctx context.Context, addr string, h http.Handler) error {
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
		c, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		return s.Shutdown(c)
	}
}
