package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

const testToken = "example-local-token-123"

func call(h interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}, method, path, body, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func TestAuthAndHealth(t *testing.T) {
	h := (server{token: testToken, started: time.Now()}).handler()
	if w := call(h, "GET", "/healthz", "", ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	for _, p := range []string{"/api/v1/build", "/api/v1/catalog"} {
		if w := call(h, "GET", p, "", ""); w.Code != 401 {
			t.Fatal(w.Code)
		}
	}
}
func TestValidation(t *testing.T) {
	h := (server{token: testToken}).handler()
	for _, b := range []string{`{}`, `{"stock":-1,"expected_version":1}`, `{"stock":1,"expected_version":0}`, `{"stock":1000001,"expected_version":1}`, `{"stock":1,"expected_version":1,"oops":1}`, `{"stock":1,"expected_version":1}{}`} {
		if w := call(h, "PATCH", "/api/v1/products/QA-PERSIST/stock", b, testToken); w.Code != 400 {
			t.Fatal(b, w.Code)
		}
	}
}
func TestRealDatabase(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires isolated seeded PostgreSQL")
	}
	db, e := pgxpool.New(context.Background(), url)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	h := (server{db, testToken, time.Now()}).handler()
	if w := call(h, "GET", "/readyz", "", ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	var ps []Product
	w := call(h, "GET", "/api/v1/catalog", "", testToken)
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &ps) != nil || len(ps) != 15 {
		t.Fatal(w.Code, w.Body.String())
	}
	var p Product
	for _, x := range ps {
		if x.SKU == "QA-PERSIST" {
			p = x
		}
	}
	body := fmt.Sprintf(`{"stock":101,"expected_version":%d}`, p.Version)
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes <- call(h, "PATCH", "/api/v1/products/QA-PERSIST/stock", body, testToken).Code
		}()
	}
	wg.Wait()
	close(codes)
	counts := map[int]int{}
	for c := range codes {
		counts[c]++
	}
	if counts[200] != 1 || counts[409] != 1 {
		t.Fatal(counts)
	}
	w = call(h, "PATCH", "/api/v1/products/NO-SUCH/stock", `{"stock":1,"expected_version":1}`, testToken)
	if w.Code != 404 {
		t.Fatal(w.Code)
	}
	var build map[string]any
	w = call(h, "GET", "/api/v1/build", "", testToken)
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &build) != nil || build["version"] == nil {
		t.Fatal(w.Code)
	}
}
