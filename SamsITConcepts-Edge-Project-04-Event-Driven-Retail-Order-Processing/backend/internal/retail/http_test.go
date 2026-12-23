package retail

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPValidation(t *testing.T) {
	h := (API{Token: "local-demo-secret"}).Handler()
	for _, tc := range []struct {
		method, path, body, token string
		want                      int
	}{{"GET", "/healthz", "", "", 200}, {"GET", "/api/v1/products", "", "", 401}, {"POST", "/api/v1/orders", `{"bad":1}`, "local-demo-secret", 400}, {"POST", "/api/v1/orders", `{"order_key":"valid-01","sku":"QA-RACE","quantity":1} {}`, "local-demo-secret", 400}} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.token != "" {
			r.Header.Set("Authorization", "Bearer "+tc.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want || len(w.Header().Get("X-Request-ID")) != 32 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
