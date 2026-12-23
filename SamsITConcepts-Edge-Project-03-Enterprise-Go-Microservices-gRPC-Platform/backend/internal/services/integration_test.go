package services

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	pb "github.com/samsitconcepts/edge-grpc/gen/retail/v1"
	"github.com/samsitconcepts/edge-grpc/internal/platform"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const testToken = "integration-test-secret"

func testDB(t *testing.T, k string) *pgxpool.Pool {
	t.Helper()
	if os.Getenv(k) == "" {
		t.Skip("integration requires fresh TEST_* databases")
	}
	p, e := platform.DB(context.Background(), os.Getenv(k))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(p.Close)
	return p
}
func start(t *testing.T, reg func(*grpc.Server)) *grpc.ClientConn {
	t.Helper()
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	s := platform.Server(testToken)
	reg(s)
	go s.Serve(l)
	t.Cleanup(s.Stop)
	c, e := platform.Client(l.Addr().String(), testToken)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

type lostResponse struct {
	pb.InventoryServiceClient
	lost atomic.Bool
}

func (f *lostResponse) Reserve(ctx context.Context, in *pb.ReserveRequest, opts ...grpc.CallOption) (*pb.Reservation, error) {
	v, e := f.InventoryServiceClient.Reserve(ctx, in, opts...)
	if e == nil && in.OrderKey == "lost-response-01" && f.lost.CompareAndSwap(false, true) {
		return nil, status.Error(codes.Unavailable, "injected lost response after commit")
	}
	return v, e
}
func TestDistributedOrders(t *testing.T) {
	pDB := testDB(t, "TEST_CATALOG_URL")
	iDB := testDB(t, "TEST_INVENTORY_URL")
	oDB := testDB(t, "TEST_ORDERS_URL")
	pc := start(t, func(s *grpc.Server) { pb.RegisterProductServiceServer(s, Product{DB: pDB}) })
	ic := start(t, func(s *grpc.Server) { pb.RegisterInventoryServiceServer(s, Inventory{DB: iDB}) })
	prod := pb.NewProductServiceClient(pc)
	inv := pb.NewInventoryServiceClient(ic)
	oc := start(t, func(s *grpc.Server) {
		pb.RegisterOrderServiceServer(s, Order{DB: oDB, Products: prod, Inventory: &lostResponse{InventoryServiceClient: inv}})
	})
	order := pb.NewOrderServiceClient(oc)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	raw, e := grpc.NewClient(pc.Target(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if e != nil {
		t.Fatal(e)
	}
	defer raw.Close()
	_, e = pb.NewProductServiceClient(raw).GetProduct(ctx, &pb.GetProductRequest{Sku: "QA-RACE"})
	if status.Code(e) != codes.Unauthenticated {
		t.Fatalf("missing auth: %v", e)
	}
	p, e := prod.GetProduct(ctx, &pb.GetProductRequest{Sku: "QA-RACE"})
	if e != nil || p.Category != "Lab" {
		t.Fatalf("product: %v %v", p, e)
	}
	initial, e := inv.GetStock(ctx, &pb.GetStockRequest{Sku: "QA-RACE"})
	if e != nil || initial.Available != 5 {
		t.Fatalf("fresh seed required: %v %v", initial, e)
	}
	var wg sync.WaitGroup
	out := make(chan *pb.Order, 8)
	errs := make(chan error, 8)
	for n := 0; n < 8; n++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			v, e := order.CreateOrder(ctx, &pb.CreateOrderRequest{OrderKey: fmt.Sprintf("race-order-%02d", n), Sku: "QA-RACE", Quantity: 1})
			if e != nil {
				errs <- e
				return
			}
			out <- v
		}(n)
	}
	wg.Wait()
	close(out)
	close(errs)
	for e := range errs {
		t.Error(e)
	}
	completed, rejected := 0, 0
	var winner string
	for v := range out {
		switch v.Status {
		case "completed":
			completed++
			winner = v.OrderKey
			if v.TotalMinor != 250 {
				t.Error("wrong total")
			}
		case "rejected":
			rejected++
			if v.Reason != "insufficient_stock" {
				t.Error(v.Reason)
			}
		default:
			t.Error(v.Status)
		}
	}
	if completed != 5 || rejected != 3 {
		t.Fatalf("completed=%d rejected=%d", completed, rejected)
	}
	stock, e := inv.GetStock(ctx, &pb.GetStockRequest{Sku: "QA-RACE"})
	if e != nil || stock.Available != 0 {
		t.Fatalf("stock: %v %v", stock, e)
	}
	t.Logf("eight concurrent RPC orders: completed=%d rejected=%d remaining=%d", completed, rejected, stock.Available)
	v, e := order.CreateOrder(ctx, &pb.CreateOrderRequest{OrderKey: winner, Sku: "QA-RACE", Quantity: 1})
	if e != nil || v.Status != "completed" {
		t.Fatalf("replay: %v %v", v, e)
	}
	_, e = order.CreateOrder(ctx, &pb.CreateOrderRequest{OrderKey: winner, Sku: "QA-RACE", Quantity: 2})
	if status.Code(e) != codes.AlreadyExists {
		t.Fatalf("conflict: %v", e)
	}
	for _, x := range []struct{ sku, reason string }{{"NO-SUCH-SKU", "unknown_product"}, {"PER-002", "inactive_product"}, {"QA-NOSTOCK", "unknown_inventory"}} {
		v, e := order.CreateOrder(ctx, &pb.CreateOrderRequest{OrderKey: "invalid-" + x.sku, Sku: x.sku, Quantity: 1})
		if e != nil || v.Status != "rejected" || v.Reason != x.reason {
			t.Fatalf("rejection: %v %v", v, e)
		}
	}
	req := &pb.CreateOrderRequest{OrderKey: "lost-response-01", Sku: "QA-LOAD", Quantity: 2}
	before, e := inv.GetStock(ctx, &pb.GetStockRequest{Sku: req.Sku})
	if e != nil {
		t.Fatal(e)
	}
	_, e = order.CreateOrder(ctx, req)
	if status.Code(e) != codes.Unavailable {
		t.Fatalf("loss: %v", e)
	}
	v, e = order.GetOrder(ctx, &pb.GetOrderRequest{OrderKey: req.OrderKey})
	if e != nil || v.Status != "pending" || !v.HasQuote {
		t.Fatalf("pending: %v %v", v, e)
	}
	v, e = order.CreateOrder(ctx, req)
	if e != nil || v.Status != "completed" {
		t.Fatalf("recover: %v %v", v, e)
	}
	after, e := inv.GetStock(ctx, &pb.GetStockRequest{Sku: req.Sku})
	if e != nil || after.Available != before.Available-2 {
		t.Fatalf("double decrement: %v %v", after, e)
	}
	var count int
	if e = iDB.QueryRow(ctx, "SELECT count(*) FROM reservations WHERE order_key=$1", req.OrderKey).Scan(&count); e != nil || count != 1 {
		t.Fatalf("reservation count=%d error=%v", count, e)
	}
	t.Logf("lost-response recovery: pending -> completed, stock delta=%d, reservation rows=%d", before.Available-after.Available, count)
}
