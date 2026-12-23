package engine

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type API struct {
	Repo       Store
	Pool       *Pool
	MaxPending int
}
type ctxKey struct{}
type capture struct {
	http.ResponseWriter
	status int
}

func (w *capture) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
		w.ResponseWriter.WriteHeader(code)
	}
}
func (w *capture) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(data)
}
func jsonOut(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, r *http.Request, status int, code, msg string) {
	jsonOut(w, status, map[string]any{"error": map[string]any{"code": code, "message": msg, "request_id": r.Context().Value(ctxKey{})}})
}
func middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b [12]byte
		if _, e := rand.Read(b[:]); e != nil {
			http.Error(w, "internal error", 500)
			return
		}
		id := hex.EncodeToString(b[:])
		r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, id))
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		cw := &capture{ResponseWriter: w}
		start := time.Now()
		defer func() {
			if p := recover(); p != nil {
				slog.Error("panic_recovered", "request_id", id)
				if cw.status == 0 {
					fail(cw, r, 500, "internal_error", "Unexpected server error")
				}
			}
			slog.Info("http_request", "request_id", id, "method", r.Method, "route", r.Pattern, "status", cw.status, "duration_ms", time.Since(start).Milliseconds())
		}()
		next.ServeHTTP(cw, r)
	})
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	mt, _, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if e != nil || mt != "application/json" {
		fail(w, r, 415, "unsupported_media_type", "Use application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 65536)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	e = d.Decode(v)
	if e == nil {
		if e = d.Decode(new(any)); e == io.EOF {
			return true
		}
		if e == nil {
			e = errors.New("trailing JSON")
		}
	}
	var max *http.MaxBytesError
	if errors.As(e, &max) {
		fail(w, r, 413, "body_too_large", "Maximum body size is 64 KiB")
	} else {
		fail(w, r, 400, "invalid_json", "Invalid JSON, field type or extra value")
	}
	return false
}
func repoError(w http.ResponseWriter, r *http.Request, e error) {
	switch {
	case errors.Is(e, ErrNotFound):
		fail(w, r, 404, "not_found", "Transaction not found")
	case errors.Is(e, ErrConflict):
		fail(w, r, 409, "key_conflict", "Key already used for different transaction data")
	case errors.Is(e, ErrBacklog):
		w.Header().Set("Retry-After", "2")
		fail(w, r, 429, "backlog_full", "Pending backlog is full; retry with the same keys")
	default:
		slog.Warn("repository_error", "request_id", r.Context().Value(ctxKey{}), "error_type", fmt.Sprintf("%T", e))
		fail(w, r, 503, "data_unavailable", "Database temporarily unavailable")
	}
}
func (a API) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, map[string]string{"status": "ok"}) })
	m.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if a.Repo.Ready(ctx) != nil || !a.Pool.Metrics().Running {
			fail(w, r, 503, "not_ready", "Database, schema or worker pool unavailable")
			return
		}
		jsonOut(w, 200, map[string]string{"status": "ready"})
	})
	m.HandleFunc("GET /api/v1/inventory", a.inventory)
	m.HandleFunc("GET /api/v1/summary", a.summary)
	m.HandleFunc("GET /api/v1/transactions", a.list)
	m.HandleFunc("GET /api/v1/transactions/{key}", a.get)
	m.HandleFunc("POST /api/v1/transactions", a.single)
	m.HandleFunc("POST /api/v1/transactions/batch", a.batch)
	return middleware(m)
}
func requestCtx(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 8*time.Second)
}
func (a API) inventory(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := requestCtx(r)
	defer cancel()
	v, e := a.Repo.Inventory(ctx)
	if e != nil {
		repoError(w, r, e)
		return
	}
	jsonOut(w, 200, map[string]any{"items": v})
}
func (a API) summary(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := requestCtx(r)
	defer cancel()
	v, e := a.Repo.Summary(ctx)
	if e != nil {
		repoError(w, r, e)
		return
	}
	jsonOut(w, 200, map[string]any{"totals": v, "pool": a.Pool.Metrics(), "max_pending": a.MaxPending})
}
func (a API) get(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !keyRE.MatchString(key) {
		fail(w, r, 400, "invalid_key", "Invalid transaction key")
		return
	}
	ctx, cancel := requestCtx(r)
	defer cancel()
	v, e := a.Repo.Get(ctx, key)
	if e != nil {
		repoError(w, r, e)
		return
	}
	jsonOut(w, 200, v)
}
func pageParam(r *http.Request, key string, def, min, max int) (int, bool) {
	s := r.URL.Query().Get(key)
	if s == "" {
		return def, true
	}
	v, e := strconv.Atoi(s)
	return v, e == nil && v >= min && v <= max
}
func (a API) list(w http.ResponseWriter, r *http.Request) {
	limit, ok := pageParam(r, "limit", 30, 1, 100)
	offset, ok2 := pageParam(r, "offset", 0, 0, 1000000)
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	if !ok || !ok2 || (status != "" && status != Pending && status != Completed && status != Rejected) {
		fail(w, r, 400, "invalid_query", "Invalid limit, offset or status")
		return
	}
	ctx, cancel := requestCtx(r)
	defer cancel()
	v, e := a.Repo.List(ctx, status, limit, offset)
	if e != nil {
		repoError(w, r, e)
		return
	}
	jsonOut(w, 200, v)
}
func (a API) single(w http.ResponseWriter, r *http.Request) {
	var i Input
	if !decode(w, r, &i) {
		return
	}
	a.submit(w, r, []Input{i})
}
func (a API) batch(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Items []Input `json:"items"`
	}
	if !decode(w, r, &body) {
		return
	}
	a.submit(w, r, body.Items)
}
func (a API) submit(w http.ResponseWriter, r *http.Request, items []Input) {
	if e := ValidateBatch(items); e != nil {
		fail(w, r, 400, "validation_error", e.Error())
		return
	}
	ctx, cancel := requestCtx(r)
	defer cancel()
	v, e := a.Repo.Submit(ctx, items, a.MaxPending)
	if e != nil {
		repoError(w, r, e)
		return
	}
	a.Pool.Wake()
	jsonOut(w, 202, map[string]any{"items": v})
}
