package services

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	pb "github.com/samsitconcepts/edge-grpc/gen/retail/v1"
	"github.com/samsitconcepts/edge-grpc/internal/platform"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"time"
)

type Order struct {
	pb.UnimplementedOrderServiceServer
	DB        *pgxpool.Pool
	Products  pb.ProductServiceClient
	Inventory pb.InventoryServiceClient
}

const orderFields = "order_key,sku,quantity,status,reason,unit_price_minor,total_minor,has_quote,created_at,updated_at"

type scanner interface{ Scan(...any) error }

func scanOrder(r scanner) (*pb.Order, error) {
	v := new(pb.Order)
	var a, b time.Time
	e := r.Scan(&v.OrderKey, &v.Sku, &v.Quantity, &v.Status, &v.Reason, &v.UnitPriceMinor, &v.TotalMinor, &v.HasQuote, &a, &b)
	if e == nil {
		v.CreatedAt = timestamppb.New(a)
		v.UpdatedAt = timestamppb.New(b)
	}
	return v, e
}
func (s Order) read(ctx context.Context, key string) (*pb.Order, error) {
	v, e := scanOrder(s.DB.QueryRow(ctx, "SELECT "+orderFields+" FROM orders WHERE order_key=$1", key))
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	if e != nil {
		return nil, platform.DataError(ctx, e)
	}
	return v, nil
}
func (s Order) GetOrder(ctx context.Context, r *pb.GetOrderRequest) (*pb.Order, error) {
	key, e := platform.Key(r.GetOrderKey())
	if e != nil {
		return nil, e
	}
	return s.read(ctx, key)
}
func (s Order) ListOrders(ctx context.Context, r *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	limit, e := platform.Limit(r.GetLimit())
	if e != nil {
		return nil, e
	}
	filter := r.GetStatus()
	if filter != "" && filter != "pending" && filter != "completed" && filter != "rejected" {
		return nil, status.Error(codes.InvalidArgument, "invalid status")
	}
	rows, e := s.DB.Query(ctx, "SELECT "+orderFields+" FROM orders WHERE ($1='' OR status=$1) ORDER BY created_at DESC,order_key LIMIT $2", filter, limit)
	if e != nil {
		return nil, platform.DataError(ctx, e)
	}
	defer rows.Close()
	out := &pb.ListOrdersResponse{Items: []*pb.Order{}}
	for rows.Next() {
		v, e := scanOrder(rows)
		if e != nil {
			return nil, platform.DataError(ctx, e)
		}
		out.Items = append(out.Items, v)
	}
	if e = rows.Err(); e != nil {
		return nil, platform.DataError(ctx, e)
	}
	return out, nil
}
func (s Order) CreateOrder(ctx context.Context, r *pb.CreateOrderRequest) (*pb.Order, error) {
	key, e := platform.Key(r.GetOrderKey())
	if e != nil {
		return nil, e
	}
	sku, e := platform.SKU(r.GetSku())
	if e != nil {
		return nil, e
	}
	q := r.GetQuantity()
	if e = platform.Quantity(q); e != nil {
		return nil, e
	}
	// Durable local intent before RPC. No database transaction is held across network I/O.
	if _, e = s.DB.Exec(ctx, "INSERT INTO orders(order_key,sku,quantity) VALUES($1,$2,$3) ON CONFLICT(order_key) DO NOTHING", key, sku, q); e != nil {
		return nil, platform.DataError(ctx, e)
	}
	v, e := s.read(ctx, key)
	if e != nil {
		return nil, e
	}
	if v.Sku != sku || v.Quantity != q {
		return nil, status.Error(codes.AlreadyExists, "order key payload mismatch")
	}
	if v.Status != "pending" {
		return v, nil
	}
	if !v.HasQuote {
		call, cancel := context.WithTimeout(ctx, 2*time.Second)
		product, pe := s.Products.GetProduct(call, &pb.GetProductRequest{Sku: sku})
		cancel()
		reason := ""
		if status.Code(pe) == codes.NotFound {
			reason = "unknown_product"
		} else if pe != nil {
			return nil, platform.UpstreamError(pe)
		} else if !product.Active {
			reason = "inactive_product"
		}
		if reason != "" {
			// Only reject while quote has not been fixed. A racing valid quote wins if already written.
			if _, e = s.DB.Exec(ctx, "UPDATE orders SET status='rejected',reason=$2,updated_at=now() WHERE order_key=$1 AND status='pending' AND NOT has_quote", key, reason); e != nil {
				return nil, platform.DataError(ctx, e)
			}
		} else {
			if product.Sku != sku || product.PriceMinor < 0 || product.PriceMinor > 100000000 {
				return nil, status.Error(codes.Internal, "invalid product response")
			}
			if _, e = s.DB.Exec(ctx, "UPDATE orders SET unit_price_minor=$2,has_quote=true,updated_at=now() WHERE order_key=$1 AND status='pending' AND NOT has_quote", key, product.PriceMinor); e != nil {
				return nil, platform.DataError(ctx, e)
			}
		}
		v, e = s.read(ctx, key)
		if e != nil {
			return nil, e
		}
		if v.Status != "pending" {
			return v, nil
		}
		if !v.HasQuote {
			return nil, status.Error(codes.Unavailable, "quote not committed; retry same order key")
		}
	}
	// Inventory owns the reservation. Same stable key avoids double decrement even after remote commit/response loss.
	call, cancel := context.WithTimeout(ctx, 2*time.Second)
	reservation, re := s.Inventory.Reserve(call, &pb.ReserveRequest{OrderKey: key, Sku: sku, Quantity: q})
	cancel()
	if re != nil {
		return nil, platform.UpstreamError(re)
	}
	if reservation.OrderKey != key || reservation.Sku != sku || reservation.Quantity != q {
		return nil, status.Error(codes.Internal, "reservation contract mismatch")
	}
	switch reservation.Status {
	case "reserved":
		_, e = s.DB.Exec(ctx, "UPDATE orders SET status='completed',total_minor=unit_price_minor*quantity,updated_at=now() WHERE order_key=$1 AND status='pending' AND has_quote", key)
	case "rejected":
		if reservation.Reason != "unknown_inventory" && reservation.Reason != "insufficient_stock" {
			return nil, status.Error(codes.Internal, "unknown reservation rejection")
		}
		_, e = s.DB.Exec(ctx, "UPDATE orders SET status='rejected',reason=$2,updated_at=now() WHERE order_key=$1 AND status='pending' AND has_quote", key, reservation.Reason)
	default:
		return nil, status.Error(codes.Unavailable, "reservation not terminal; retry same order key")
	}
	if e != nil {
		return nil, platform.DataError(ctx, e)
	}
	return s.read(ctx, key)
}
