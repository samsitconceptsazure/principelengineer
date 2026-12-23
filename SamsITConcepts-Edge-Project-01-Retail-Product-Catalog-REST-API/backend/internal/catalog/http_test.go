package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeRepo struct {
	Repository
	err error
}

func (f fakeRepo) Ready(context.Context) error { return f.err }
func (f fakeRepo) Create(_ context.Context, i Input) (Product, error) {
	return Product{ID: 12, SKU: i.SKU, Version: 1}, f.err
}
func (f fakeRepo) Get(context.Context, int64) (Product, error) { return Product{ID: 12}, f.err }
func (f fakeRepo) List(_ context.Context, q Query) (Page, error) {
	return Page{Items: []Product{}, Limit: q.Limit, Offset: q.Offset}, f.err
}
func (f fakeRepo) Update(_ context.Context, id int64, i UpdateInput) (Product, error) {
	return Product{ID: id, Version: i.Version + 1}, f.err
}
func (f fakeRepo) Delete(context.Context, int64, int64) error { return f.err }

const validJSON = `{"sku":"ABC-01","name":"Rice","category":"Grocery","description":"","price_minor":100,"stock":0,"active":false}`

func TestHTTP(t *testing.T) {
	cases := []struct {
		name, method, path, body string
		repoErr                  error
		want                     int
	}{
		{"health", "GET", "/healthz", "", nil, 200}, {"ready", "GET", "/readyz", "", nil, 200}, {"db down", "GET", "/readyz", "", errors.New("down"), 503},
		{"create", "POST", "/api/v1/products", validJSON, nil, 201}, {"duplicate", "POST", "/api/v1/products", validJSON, ErrDuplicate, 409},
		{"unknown field", "POST", "/api/v1/products", `{"extra":true}`, nil, 400}, {"extra json", "POST", "/api/v1/products", validJSON + " {}", nil, 400},
		{"missing required", "POST", "/api/v1/products", `{}`, nil, 400}, {"bad id", "GET", "/api/v1/products/foo", "", nil, 400},
		{"missing product", "GET", "/api/v1/products/5", "", ErrNotFound, 404}, {"database unavailable", "GET", "/api/v1/products/5", "", errors.New("private detail"), 503},
		{"bad pagination", "GET", "/api/v1/products?limit=0", "", nil, 400}, {"page", "GET", "/api/v1/products?limit=2&offset=5", "", nil, 200},
		{"missing delete version", "DELETE", "/api/v1/products/1", "", nil, 400}, {"delete", "DELETE", "/api/v1/products/1?version=1", "", nil, 204},
		{"stale delete", "DELETE", "/api/v1/products/1?version=1", "", ErrConflict, 409}, {"update", "PUT", "/api/v1/products/1", validJSON[:len(validJSON)-1] + `,"version":1}`, nil, 200},
		{"unknown route", "GET", "/api/v1/x", "", nil, 404}, {"method", "PATCH", "/api/v1/products", "", nil, 405},
		{"too large", "POST", "/api/v1/products", `{"name":"` + strings.Repeat("a", 66000) + `"}`, nil, 413},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := Router(fakeRepo{err: tc.repoErr})
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("status %d want %d body %s", w.Code, tc.want, w.Body.String())
			}
			if w.Header().Get("X-Request-ID") == "" {
				t.Fatal("missing request ID")
			}
			if w.Code >= 400 {
				var payload struct {
					Error struct {
						RequestID string `json:"request_id"`
					} `json:"error"`
				}
				if json.Unmarshal(w.Body.Bytes(), &payload) != nil || payload.Error.RequestID != w.Header().Get("X-Request-ID") {
					t.Fatal("error ID mismatch")
				}
				if strings.Contains(w.Body.String(), "private detail") {
					t.Fatal("internal detail leaked")
				}
			}
		})
	}
}
