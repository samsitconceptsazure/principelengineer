package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	pb "github.com/samsitconcepts/edge-grpc/gen/retail/v1"
	"github.com/samsitconcepts/edge-grpc/internal/platform"
	"google.golang.org/grpc/codes"
	hp "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type Gateway struct {
	Product   pb.ProductServiceClient
	Inventory pb.InventoryServiceClient
	Order     pb.OrderServiceClient
	Health    map[string]hp.HealthClient
	Token     string
}

func jsonOut(w http.ResponseWriter, n int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(n)
	_ = json.NewEncoder(w).Encode(v)
}
func problem(w http.ResponseWriter, e error) {
	c := status.Code(e)
	n := 500
	msg := status.Convert(e).Message()
	switch c {
	case codes.InvalidArgument:
		n = 400
	case codes.Unauthenticated:
		n = 401
	case codes.PermissionDenied:
		n = 403
	case codes.NotFound:
		n = 404
	case codes.AlreadyExists, codes.FailedPrecondition:
		n = 409
	case codes.ResourceExhausted:
		n = 429
	case codes.DeadlineExceeded:
		n = 504
	case codes.Unavailable, codes.Canceled:
		n = 503
	default:
		msg = "internal error"
	}
	jsonOut(w, n, map[string]string{"code": c.String(), "error": msg})
}
func result(w http.ResponseWriter, v proto.Message, e error) {
	if e != nil {
		problem(w, e)
		return
	}
	b, e := (protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true}).Marshal(v)
	if e != nil {
		problem(w, status.Error(codes.Internal, "serialization error"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(b)
}
func limit(r *http.Request) (int32, error) {
	s := r.URL.Query().Get("limit")
	if s == "" {
		return 0, nil
	}
	v, e := strconv.ParseInt(s, 10, 32)
	if e != nil || v < 1 || v > 100 {
		return 0, status.Error(codes.InvalidArgument, "limit must be 1–100")
	}
	return int32(v), nil
}
func (g Gateway) health(ctx context.Context) map[string]string {
	m := map[string]string{}
	for n, c := range g.Health {
		call, cancel := context.WithTimeout(ctx, 1300*time.Millisecond)
		v, e := c.Check(call, &hp.HealthCheckRequest{})
		cancel()
		m[n] = "DOWN"
		if e == nil && v.Status == hp.HealthCheckResponse_SERVING {
			m[n] = "UP"
		}
	}
	return m
}

type recorder struct {
	http.ResponseWriter
	n int
}

func (w *recorder) WriteHeader(n int) { w.n = n; w.ResponseWriter.WriteHeader(n) }
func (g Gateway) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, map[string]string{"status": "UP"}) })
	m.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		h := g.health(r.Context())
		n := 200
		for _, s := range h {
			if s != "UP" {
				n = 503
			}
		}
		jsonOut(w, n, h)
	})
	m.HandleFunc("GET /api/v1/services", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, g.health(r.Context())) })
	m.HandleFunc("GET /api/v1/products", func(w http.ResponseWriter, r *http.Request) {
		n, e := limit(r)
		if e != nil {
			problem(w, e)
			return
		}
		v, e := g.Product.ListProducts(r.Context(), &pb.ListProductsRequest{Limit: n})
		result(w, v, e)
	})
	m.HandleFunc("GET /api/v1/products/{sku}", func(w http.ResponseWriter, r *http.Request) {
		v, e := g.Product.GetProduct(r.Context(), &pb.GetProductRequest{Sku: r.PathValue("sku")})
		result(w, v, e)
	})
	m.HandleFunc("GET /api/v1/inventory", func(w http.ResponseWriter, r *http.Request) {
		n, e := limit(r)
		if e != nil {
			problem(w, e)
			return
		}
		v, e := g.Inventory.ListStock(r.Context(), &pb.ListStockRequest{Limit: n})
		result(w, v, e)
	})
	m.HandleFunc("GET /api/v1/inventory/{sku}", func(w http.ResponseWriter, r *http.Request) {
		v, e := g.Inventory.GetStock(r.Context(), &pb.GetStockRequest{Sku: r.PathValue("sku")})
		result(w, v, e)
	})
	m.HandleFunc("GET /api/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		n, e := limit(r)
		if e != nil {
			problem(w, e)
			return
		}
		v, e := g.Order.ListOrders(r.Context(), &pb.ListOrdersRequest{Limit: n, Status: r.URL.Query().Get("status")})
		result(w, v, e)
	})
	m.HandleFunc("GET /api/v1/orders/{key}", func(w http.ResponseWriter, r *http.Request) {
		v, e := g.Order.GetOrder(r.Context(), &pb.GetOrderRequest{OrderKey: r.PathValue("key")})
		result(w, v, e)
	})
	m.HandleFunc("POST /api/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		b := http.MaxBytesReader(w, r.Body, 64*1024)
		defer b.Close()
		d := json.NewDecoder(b)
		d.DisallowUnknownFields()
		var input struct {
			OrderKey string `json:"order_key"`
			SKU      string `json:"sku"`
			Quantity int32  `json:"quantity"`
		}
		if e := d.Decode(&input); e != nil {
			problem(w, status.Error(codes.InvalidArgument, "invalid order JSON"))
			return
		}
		if e := d.Decode(new(any)); e != io.EOF {
			problem(w, status.Error(codes.InvalidArgument, "expected one JSON object"))
			return
		}
		v, e := g.Order.CreateOrder(r.Context(), &pb.CreateOrderRequest{OrderKey: input.OrderKey, Sku: input.SKU, Quantity: input.Quantity})
		result(w, v, e)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := platform.WithID(r.Context(), r.Header.Get("X-Request-ID"))
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		r = r.WithContext(ctx)
		w.Header().Set("X-Request-ID", platform.ID(ctx))
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		rw := &recorder{ResponseWriter: w, n: 200}
		start := time.Now()
		defer func() {
			slog.Info("http_request", "request_id", platform.ID(ctx), "method", r.Method, "route", r.Pattern, "status", rw.n, "duration_ms", time.Since(start).Milliseconds())
		}()
		if r.URL.Path != "/healthz" && r.URL.Path != "/readyz" && !platform.EqualToken(r.Header.Get("Authorization"), g.Token) {
			rw.Header().Set("WWW-Authenticate", "Bearer")
			problem(rw, status.Error(codes.Unauthenticated, "missing or invalid API token"))
			return
		}
		m.ServeHTTP(rw, r)
	})
}
func Serve(ctx context.Context, addr string, h http.Handler) error {
	s := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 * 1024}
	errc := make(chan error, 1)
	go func() { slog.Info("http_listening", "address", addr); errc <- s.ListenAndServe() }()
	select {
	case e := <-errc:
		if e != http.ErrServerClosed {
			return fmt.Errorf("HTTP server: %w", e)
		}
		return nil
	case <-ctx.Done():
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.Shutdown(c)
	}
}
