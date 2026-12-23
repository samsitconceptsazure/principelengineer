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
)

type Product struct {
	pb.UnimplementedProductServiceServer
	DB *pgxpool.Pool
}

func (s Product) GetProduct(ctx context.Context, r *pb.GetProductRequest) (*pb.Product, error) {
	sku, e := platform.SKU(r.GetSku())
	if e != nil {
		return nil, e
	}
	p := new(pb.Product)
	e = s.DB.QueryRow(ctx, "SELECT sku,name,price_minor,active,category,description FROM products WHERE sku=$1", sku).Scan(&p.Sku, &p.Name, &p.PriceMinor, &p.Active, &p.Category, &p.Description)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "product not found")
	}
	if e != nil {
		return nil, platform.DataError(ctx, e)
	}
	return p, nil
}
func (s Product) ListProducts(ctx context.Context, r *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	limit, e := platform.Limit(r.GetLimit())
	if e != nil {
		return nil, e
	}
	rows, e := s.DB.Query(ctx, "SELECT sku,name,price_minor,active,category,description FROM products ORDER BY sku LIMIT $1", limit)
	if e != nil {
		return nil, platform.DataError(ctx, e)
	}
	defer rows.Close()
	out := &pb.ListProductsResponse{Items: []*pb.Product{}}
	for rows.Next() {
		p := new(pb.Product)
		if e = rows.Scan(&p.Sku, &p.Name, &p.PriceMinor, &p.Active, &p.Category, &p.Description); e != nil {
			return nil, platform.DataError(ctx, e)
		}
		out.Items = append(out.Items, p)
	}
	if e = rows.Err(); e != nil {
		return nil, platform.DataError(ctx, e)
	}
	return out, nil
}
