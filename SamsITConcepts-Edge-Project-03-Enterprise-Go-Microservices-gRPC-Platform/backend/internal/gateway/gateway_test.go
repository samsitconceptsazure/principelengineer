package gateway

import (
	"context"
	pb "github.com/samsitconcepts/edge-grpc/gen/retail/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeProduct struct{ pb.ProductServiceClient }

func (fakeProduct) GetProduct(_ context.Context, in *pb.GetProductRequest, _ ...grpc.CallOption) (*pb.Product, error) {
	if in.Sku == "BAD" {
		return nil, status.Error(codes.NotFound, "product not found")
	}
	return &pb.Product{Sku: in.Sku, PriceMinor: 250, Active: true}, nil
}

type fakeOrder struct{ pb.OrderServiceClient }

func (fakeOrder) CreateOrder(_ context.Context, in *pb.CreateOrderRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	if in.OrderKey == "conflict-01" {
		return nil, status.Error(codes.AlreadyExists, "mismatch")
	}
	return nil, status.Error(codes.Unavailable, "retry same key")
}
func TestHTTPContract(t *testing.T) {
	h := Gateway{Product: fakeProduct{}, Order: fakeOrder{}, Token: "gateway-token-value"}.Handler()
	for _, x := range []struct {
		method, path, body, token string
		code                      int
		contains                  string
	}{{"GET", "/healthz", "", "", 200, "UP"}, {"GET", "/api/v1/products/QA-RACE", "", "", 401, "Unauthenticated"}, {"GET", "/api/v1/products/QA-RACE", "", "gateway-token-value", 200, `"price_minor":"250"`}, {"GET", "/api/v1/products/BAD", "", "gateway-token-value", 404, "NotFound"}, {"GET", "/api/v1/products?limit=abc", "", "gateway-token-value", 400, "InvalidArgument"}, {"POST", "/api/v1/orders", `{"extra":1}`, "gateway-token-value", 400, "InvalidArgument"}, {"POST", "/api/v1/orders", `{"order_key":"conflict-01","sku":"QA-RACE","quantity":1}`, "gateway-token-value", 409, "AlreadyExists"}, {"POST", "/api/v1/orders", `{"order_key":"retry-001","sku":"QA-RACE","quantity":1}`, "gateway-token-value", 503, "Unavailable"}} {
		r := httptest.NewRequest(x.method, x.path, strings.NewReader(x.body))
		if x.token != "" {
			r.Header.Set("Authorization", "Bearer "+x.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != x.code || !strings.Contains(w.Body.String(), x.contains) || len(w.Header().Get("X-Request-ID")) != 24 {
			t.Errorf("%s: got %d %s", x.path, w.Code, w.Body.String())
		}
	}
}
