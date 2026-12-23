package main

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
)

func target(n string, s *httptest.Server) Target { u, _ := url.Parse(s.URL); return Target{n, u} }
func stub(n string, status int) *httptest.Server {
	return httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/internal/catalog" {
			jsonOut(w, status, Payload{[]Product{{SKU: "QA-PERSIST"}}, n})
		} else {
			jsonOut(w, status, map[string]string{"status": "UP"})
		}
	}))
}
func testGateway(a, b *httptest.Server) *gateway {
	roots := x509.NewCertPool()
	roots.AddCert(a.Certificate())
	roots.AddCert(b.Certificate())
	return &gateway{targets: []Target{target("catalog-a", a), target("catalog-b", b)}, roots: roots, client: newClient(roots), apiToken: "test-api-token-123", internalToken: "test-internal-token-123"}
}
func TestRoundRobin(t *testing.T) {
	a, b := stub("catalog-a", 200), stub("catalog-b", 200)
	defer a.Close()
	defer b.Close()
	g := testGateway(a, b)
	for _, n := range []string{"catalog-a", "catalog-b", "catalog-a"} {
		r, c := g.fetch(context.Background(), "id")
		if c != 200 || r.ServedBy != n || len(r.Attempts) != 1 {
			t.Fatal(c, r)
		}
	}
}
func TestFailover(t *testing.T) {
	a, b := stub("catalog-a", 503), stub("catalog-b", 200)
	defer a.Close()
	defer b.Close()
	g := testGateway(a, b)
	r, c := g.fetch(context.Background(), "id")
	if c != 200 || r.ServedBy != "catalog-b" || len(r.Attempts) != 2 || r.Attempts[0].Status != 503 {
		t.Fatal(c, r)
	}
}
func TestDoubleFailure(t *testing.T) {
	a, b := stub("catalog-a", 503), stub("catalog-b", 503)
	defer a.Close()
	defer b.Close()
	g := testGateway(a, b)
	r, c := g.fetch(context.Background(), "id")
	if c != 503 || len(r.Items) != 0 || len(r.Attempts) != 2 {
		t.Fatal(c, r)
	}
}
func TestNoRetryAuth(t *testing.T) {
	a, b := stub("catalog-a", 401), stub("catalog-b", 200)
	defer a.Close()
	defer b.Close()
	g := testGateway(a, b)
	r, c := g.fetch(context.Background(), "id")
	if c != 502 || len(r.Attempts) != 1 {
		t.Fatal(c, r)
	}
}
func TestTLSVerification(t *testing.T) {
	a, b := stub("catalog-a", 200), stub("catalog-b", 200)
	defer a.Close()
	defer b.Close()
	g := testGateway(a, b)
	g.client = newClient(x509.NewCertPool())
	r, c := g.fetch(context.Background(), "id")
	if c != 503 || len(r.Attempts) != 2 || r.Attempts[0].Error != "tls verification" {
		t.Fatal(c, r)
	}
}
func TestAPIAuth(t *testing.T) {
	a, b := stub("catalog-a", 200), stub("catalog-b", 200)
	defer a.Close()
	defer b.Close()
	g := testGateway(a, b)
	for _, path := range []string{"/api/v1/catalog", "/api/v1/network"} {
		w := httptest.NewRecorder()
		g.handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 401 {
			t.Fatal(w.Code)
		}
	}
}
func TestRealDatabase(t *testing.T) {
	u := os.Getenv("TEST_DATABASE_URL")
	if u == "" {
		t.Skip("requires seeded PostgreSQL")
	}
	db, e := pgxpool.New(context.Background(), u)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	h := catalog{db, "catalog-a", "test-token-123456"}.handler()
	r := httptest.NewRequest("GET", "/internal/catalog", nil)
	r.Header.Set("Authorization", "Bearer test-token-123456")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var p Payload
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &p) != nil || len(p.Items) != 15 || p.ServedBy != "catalog-a" {
		t.Fatal(w.Code, w.Body.String())
	}
}
