package main

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestAuthAndSystem(t *testing.T) {
	s := server{token: "example-test-token-123", started: time.Now()}
	h := s.handler()
	for _, p := range []string{"/api/v1/catalog", "/api/v1/system"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 401 {
			t.Fatal(w.Code)
		}
	}
	r := httptest.NewRequest("GET", "/api/v1/system", nil)
	r.Header.Set("Authorization", "Bearer "+s.token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var m map[string]any
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &m) != nil || m["pid"] == nil {
		t.Fatal(w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
func TestLoadBounds(t *testing.T) {
	for _, k := range []string{"cpu", "memory", "disk"} {
		if load(context.Background(), k, 31) == nil || load(context.Background(), k, 0) == nil {
			t.Fatal("invalid duration")
		}
	}
	if load(context.Background(), "unknown", 1) == nil {
		t.Fatal("invalid mode")
	}
}
func TestLoadCancellation(t *testing.T) {
	for _, k := range []string{"cpu", "memory", "disk"} {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if e := load(ctx, k, 1); e != nil {
			t.Fatal(e)
		}
	}
}
func TestRealDatabase(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires seeded isolated PostgreSQL")
	}
	db, e := pgxpool.New(context.Background(), url)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	s := server{db, "example-test-token-123", time.Now()}
	h := s.handler()
	for _, p := range []string{"/readyz", "/api/v1/catalog", "/api/v1/system"} {
		r := httptest.NewRequest(http.MethodGet, p, nil)
		r.Header.Set("Authorization", "Bearer "+s.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal(p, w.Code, w.Body.String())
		}
		if p == "/api/v1/catalog" {
			var rows []product
			if json.Unmarshal(w.Body.Bytes(), &rows) != nil || len(rows) != 12 {
				t.Fatal(w.Body.String())
			}
		}
	}
}
