package main

import (
	"context"
	"flag"
	"fmt"
	pb "github.com/samsitconcepts/edge-grpc/gen/legacyv0"
	"github.com/samsitconcepts/edge-grpc/internal/platform"
	"google.golang.org/protobuf/encoding/protojson"
	"os"
	"time"
)

func run() error {
	target := flag.String("target", "127.0.0.1:50051", "gRPC endpoint")
	sku := flag.String("sku", "QA-RACE", "SKU")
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
	v, e := pb.NewProductServiceClient(c).GetProduct(ctx, &pb.GetProductRequest{Sku: *sku})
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
