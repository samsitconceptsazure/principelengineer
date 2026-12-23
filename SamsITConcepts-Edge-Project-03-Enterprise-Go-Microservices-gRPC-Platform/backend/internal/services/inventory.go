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
	"time"
)

type Inventory struct {
	pb.UnimplementedInventoryServiceServer
	DB *pgxpool.Pool
}

func rollback(tx pgx.Tx) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = tx.Rollback(ctx)
}
func (s Inventory) GetStock(ctx context.Context, r *pb.GetStockRequest) (*pb.Stock, error) {
	sku, e := platform.SKU(r.GetSku())
	if e != nil {
		return nil, e
	}
	v := new(pb.Stock)
	e = s.DB.QueryRow(ctx, "SELECT sku,available FROM stock WHERE sku=$1", sku).Scan(&v.Sku, &v.Available)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "inventory SKU not found")
	}
	if e != nil {
		return nil, platform.DataError(ctx, e)
	}
	return v, nil
}
func (s Inventory) ListStock(ctx context.Context, r *pb.ListStockRequest) (*pb.ListStockResponse, error) {
	limit, e := platform.Limit(r.GetLimit())
	if e != nil {
		return nil, e
	}
	rows, e := s.DB.Query(ctx, "SELECT sku,available FROM stock ORDER BY sku LIMIT $1", limit)
	if e != nil {
		return nil, platform.DataError(ctx, e)
	}
	defer rows.Close()
	out := &pb.ListStockResponse{Items: []*pb.Stock{}}
	for rows.Next() {
		v := new(pb.Stock)
		if e = rows.Scan(&v.Sku, &v.Available); e != nil {
			return nil, platform.DataError(ctx, e)
		}
		out.Items = append(out.Items, v)
	}
	if e = rows.Err(); e != nil {
		return nil, platform.DataError(ctx, e)
	}
	return out, nil
}
func (s Inventory) Reserve(ctx context.Context, r *pb.ReserveRequest) (*pb.Reservation, error) {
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
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return nil, platform.DataError(ctx, e)
	}
	defer rollback(tx)
	// Unique key insertion is the serialization point for concurrent replays.
	v := new(pb.Reservation)
	e = tx.QueryRow(ctx, "INSERT INTO reservations(order_key,sku,quantity,status) VALUES($1,$2,$3,'pending') ON CONFLICT(order_key) DO NOTHING RETURNING order_key,sku,quantity,status,reason", key, sku, q).Scan(&v.OrderKey, &v.Sku, &v.Quantity, &v.Status, &v.Reason)
	if errors.Is(e, pgx.ErrNoRows) {
		e = tx.QueryRow(ctx, "SELECT order_key,sku,quantity,status,reason FROM reservations WHERE order_key=$1", key).Scan(&v.OrderKey, &v.Sku, &v.Quantity, &v.Status, &v.Reason)
		if e != nil {
			return nil, platform.DataError(ctx, e)
		}
		if v.Sku != sku || v.Quantity != q {
			return nil, status.Error(codes.AlreadyExists, "reservation key payload mismatch")
		}
		if v.Status == "pending" {
			return nil, status.Error(codes.FailedPrecondition, "unexpected pending reservation; operator review required")
		}
		if e = tx.Commit(ctx); e != nil {
			return nil, platform.DataError(ctx, e)
		}
		return v, nil
	}
	if e != nil {
		return nil, platform.DataError(ctx, e)
	}
	var available int32
	e = tx.QueryRow(ctx, "SELECT available FROM stock WHERE sku=$1 FOR UPDATE", sku).Scan(&available)
	switch {
	case errors.Is(e, pgx.ErrNoRows):
		v.Status = "rejected"
		v.Reason = "unknown_inventory"
	case e != nil:
		return nil, platform.DataError(ctx, e)
	case available < q:
		v.Status = "rejected"
		v.Reason = "insufficient_stock"
	default:
		tag, err := tx.Exec(ctx, "UPDATE stock SET available=available-$2 WHERE sku=$1 AND available >= $2", sku, q)
		if err != nil {
			return nil, platform.DataError(ctx, err)
		}
		if tag.RowsAffected() != 1 {
			return nil, status.Error(codes.Internal, "inventory invariant violation")
		}
		v.Status = "reserved"
	}
	if _, e = tx.Exec(ctx, "UPDATE reservations SET status=$2,reason=$3 WHERE order_key=$1", key, v.Status, v.Reason); e != nil {
		return nil, platform.DataError(ctx, e)
	}
	if e = tx.Commit(ctx); e != nil {
		return nil, platform.DataError(ctx, e)
	}
	return v, nil
}
