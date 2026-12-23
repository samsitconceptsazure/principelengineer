package main

import (
	"context"
	"flag"
	"fmt"
	pb "github.com/samsitconcepts/edge-grpc/gen/retail/v1"
	"github.com/samsitconcepts/edge-grpc/internal/platform"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"os"
	"time"
)

func run() error {
	target := flag.String("target", "127.0.0.1:50051", "gRPC endpoint")
	sku := flag.String("sku", "QA-RACE", "SKU")
	op := flag.String("operation", "product", "product|stock|order")
	key := flag.String("key", "rpc-demo-001", "order key")
	q := flag.Int("quantity", 1, "quantity")
	flag.Parse()
	token, e := platform.RequireToken("INTERNAL_TOKEN")
	if e != nil {
		return e
	}
	c, e := platform.Client(*target, token)
	if e != nil {
		return e
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var v proto.Message
	switch *op {
	case "product":
		v, e = pb.NewProductServiceClient(c).GetProduct(ctx, &pb.GetProductRequest{Sku: *sku})
	case "stock":
		v, e = pb.NewInventoryServiceClient(c).GetStock(ctx, &pb.GetStockRequest{Sku: *sku})
	case "order":
		if *q < 1 || *q > 1000 {
			return fmt.Errorf("quantity must be 1–1000")
		}
		v, e = pb.NewOrderServiceClient(c).CreateOrder(ctx, &pb.CreateOrderRequest{OrderKey: *key, Sku: *sku, Quantity: int32(*q)})
	default:
		return fmt.Errorf("unknown operation")
	}
	if e != nil {
		return e
	}
	b, e := (protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true}).Marshal(v)
	fmt.Println(string(b))
	return e
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
