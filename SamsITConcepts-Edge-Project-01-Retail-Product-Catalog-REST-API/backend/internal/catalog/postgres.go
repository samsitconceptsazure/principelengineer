package catalog

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct{ Pool *pgxpool.Pool }

const fields = "id, sku, name, description, category, price_minor, stock, active, version, created_at, updated_at"

type scanner interface{ Scan(...any) error }

func scan(s scanner) (Product, error) {
	var p Product
	err := s.Scan(&p.ID, &p.SKU, &p.Name, &p.Description, &p.Category, &p.PriceMinor, &p.Stock, &p.Active, &p.Version, &p.CreatedAt, &p.UpdatedAt)
	return p, mapError(err)
}
func mapError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrDuplicate
	}
	return err
}
func (r Postgres) Ready(ctx context.Context) error {
	var exists bool
	err := r.Pool.QueryRow(ctx, "SELECT to_regclass('public.products') IS NOT NULL").Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("schema not initialized")
	}
	return nil
}
func (r Postgres) List(ctx context.Context, q Query) (Page, error) {
	// A read-only repeatable-read transaction keeps count and page in one snapshot.
	p := Page{Items: []Product{}, Limit: q.Limit, Offset: q.Offset}
	tx, err := r.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return p, err
	}
	defer tx.Rollback(ctx)
	// strpos treats search as literal text, not a SQL wildcard.
	const where = " WHERE ($1='' OR strpos(lower(name),lower($1))>0 OR strpos(lower(sku),lower($1))>0) AND ($2='' OR lower(category)=lower($2))"
	if err = tx.QueryRow(ctx, "SELECT count(*) FROM products"+where, q.Search, q.Category).Scan(&p.Total); err != nil {
		return p, err
	}
	rows, err := tx.Query(ctx, "SELECT "+fields+" FROM products"+where+" ORDER BY id LIMIT $3 OFFSET $4", q.Search, q.Category, q.Limit, q.Offset)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	for rows.Next() {
		item, e := scan(rows)
		if e != nil {
			return p, e
		}
		p.Items = append(p.Items, item)
	}
	if err = rows.Err(); err != nil {
		return p, err
	}
	rows.Close()
	return p, tx.Commit(ctx)
}
func (r Postgres) Get(ctx context.Context, id int64) (Product, error) {
	return scan(r.Pool.QueryRow(ctx, "SELECT "+fields+" FROM products WHERE id=$1", id))
}
func (r Postgres) Create(ctx context.Context, i Input) (Product, error) {
	return scan(r.Pool.QueryRow(ctx, "INSERT INTO products(sku,name,description,category,price_minor,stock,active) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING "+fields, i.SKU, i.Name, i.Description, i.Category, *i.PriceMinor, *i.Stock, *i.Active))
}
func (r Postgres) Update(ctx context.Context, id int64, i UpdateInput) (Product, error) {
	p, err := scan(r.Pool.QueryRow(ctx, "UPDATE products SET sku=$1,name=$2,description=$3,category=$4,price_minor=$5,stock=$6,active=$7,version=version+1,updated_at=now() WHERE id=$8 AND version=$9 RETURNING "+fields, i.SKU, i.Name, i.Description, i.Category, *i.PriceMinor, *i.Stock, *i.Active, id, i.Version))
	if errors.Is(err, ErrNotFound) {
		_, e := r.Get(ctx, id)
		if e == nil {
			return p, ErrConflict
		}
		return p, e
	}
	return p, err
}
func (r Postgres) Delete(ctx context.Context, id, version int64) error {
	tag, err := r.Pool.Exec(ctx, "DELETE FROM products WHERE id=$1 AND version=$2", id, version)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		_, e := r.Get(ctx, id)
		if e == nil {
			return ErrConflict
		}
		return e
	}
	return nil
}
