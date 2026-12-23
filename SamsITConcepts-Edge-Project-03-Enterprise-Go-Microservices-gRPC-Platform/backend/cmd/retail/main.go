package main

import (
	"context"
	"fmt"
	pb "github.com/samsitconcepts/edge-grpc/gen/retail/v1"
	"github.com/samsitconcepts/edge-grpc/internal/gateway"
	"github.com/samsitconcepts/edge-grpc/internal/platform"
	"github.com/samsitconcepts/edge-grpc/internal/services"
	hp "google.golang.org/grpc/health/grpc_health_v1"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func run(ctx context.Context, role string) error {
	if role == "check" {
		c, e := platform.Client(platform.Env("HEALTH_TARGET", "127.0.0.1:50051"), "")
		if e != nil {
			return e
		}
		defer c.Close()
		call, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		v, e := hp.NewHealthClient(c).Check(call, &hp.HealthCheckRequest{})
		if e != nil {
			return e
		}
		if v.Status != hp.HealthCheckResponse_SERVING {
			return fmt.Errorf("not serving")
		}
		return nil
	}
	token, e := platform.RequireToken("INTERNAL_TOKEN")
	if e != nil {
		return e
	}
	if role == "gateway" || role == "order" {
		p, e := platform.Client(platform.Env("PRODUCT_TARGET", "127.0.0.1:50051"), token)
		if e != nil {
			return e
		}
		defer p.Close()
		i, e := platform.Client(platform.Env("INVENTORY_TARGET", "127.0.0.1:50052"), token)
		if e != nil {
			return e
		}
		defer i.Close()
		if role == "gateway" {
			api, e := platform.RequireToken("API_TOKEN")
			if e != nil {
				return e
			}
			if api == token {
				return fmt.Errorf("API_TOKEN and INTERNAL_TOKEN must differ")
			}
			o, e := platform.Client(platform.Env("ORDER_TARGET", "127.0.0.1:50053"), token)
			if e != nil {
				return e
			}
			defer o.Close()
			g := gateway.Gateway{Product: pb.NewProductServiceClient(p), Inventory: pb.NewInventoryServiceClient(i), Order: pb.NewOrderServiceClient(o), Token: api, Health: map[string]hp.HealthClient{"product": hp.NewHealthClient(p), "inventory": hp.NewHealthClient(i), "order": hp.NewHealthClient(o)}}
			return gateway.Serve(ctx, platform.Env("LISTEN_ADDR", "127.0.0.1:8083"), g.Handler())
		}
		db, e := platform.DB(ctx, os.Getenv("DATABASE_URL"))
		if e != nil {
			return e
		}
		defer db.Close()
		s := platform.Server(token)
		pb.RegisterOrderServiceServer(s, services.Order{DB: db, Products: pb.NewProductServiceClient(p), Inventory: pb.NewInventoryServiceClient(i)})
		hp.RegisterHealthServer(s, platform.DBHealth{Pool: db, Table: "public.orders"})
		return platform.Serve(ctx, platform.Env("LISTEN_ADDR", "127.0.0.1:50053"), s)
	}
	if role != "product" && role != "inventory" {
		return fmt.Errorf("expected product, inventory, order, gateway or check")
	}
	db, e := platform.DB(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		return e
	}
	defer db.Close()
	s := platform.Server(token)
	addr := "127.0.0.1:50051"
	table := "public.products"
	if role == "product" {
		pb.RegisterProductServiceServer(s, services.Product{DB: db})
	} else {
		addr = "127.0.0.1:50052"
		table = "public.stock"
		pb.RegisterInventoryServiceServer(s, services.Inventory{DB: db})
	}
	hp.RegisterHealthServer(s, platform.DBHealth{Pool: db, Table: table})
	return platform.Serve(ctx, platform.Env("LISTEN_ADDR", addr), s)
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: retail product|inventory|order|gateway|check")
		os.Exit(2)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if e := run(ctx, os.Args[1]); e != nil {
		slog.Error("server_exit", "error", e.Error())
		os.Exit(1)
	}
}
