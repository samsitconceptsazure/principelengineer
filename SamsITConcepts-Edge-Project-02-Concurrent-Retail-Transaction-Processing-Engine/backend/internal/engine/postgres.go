package engine

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type Postgres struct{ Pool *pgxpool.Pool }

const columns = "id,request_key,sku,quantity,store,status,reason,total_minor,created_at,finished_at"

type scanner interface{ Scan(...any) error }

func scan(s scanner) (Transaction, error) {
	var t Transaction
	e := s.Scan(&t.ID, &t.Key, &t.SKU, &t.Quantity, &t.Store, &t.Status, &t.Reason, &t.TotalMinor, &t.CreatedAt, &t.FinishedAt)
	if errors.Is(e, pgx.ErrNoRows) {
		e = ErrNotFound
	}
	return t, e
}
func (r Postgres) Ready(ctx context.Context) error {
	var ok bool
	e := r.Pool.QueryRow(ctx, `SELECT to_regclass('public.inventory') IS NOT NULL AND to_regclass('public.retail_transactions') IS NOT NULL AND to_regclass('public.sales_ledger') IS NOT NULL`).Scan(&ok)
	if e != nil {
		return e
	}
	if !ok {
		return errors.New("missing schema")
	}
	return nil
}

// A transaction-scoped advisory lock serializes admission decisions, including across API replicas.
// Worker transactions need no admission lock and can complete while submissions run.
func (r Postgres) Submit(ctx context.Context, items []Input, maxPending int) ([]Transaction, error) {
	tx, e := r.Pool.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer rollback(tx)
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(20260202)"); e != nil {
		return nil, e
	}
	var pending int
	if e = tx.QueryRow(ctx, "SELECT count(*) FROM retail_transactions WHERE status='pending'").Scan(&pending); e != nil {
		return nil, e
	}
	result := make([]Transaction, 0, len(items))
	inserted := 0
	for _, i := range items {
		t, e := scan(tx.QueryRow(ctx, "INSERT INTO retail_transactions(request_key,sku,quantity,store) VALUES($1,$2,$3,$4) ON CONFLICT(request_key) DO NOTHING RETURNING "+columns, i.Key, i.SKU, i.Quantity, i.Store))
		if errors.Is(e, ErrNotFound) {
			t, e = scan(tx.QueryRow(ctx, "SELECT "+columns+" FROM retail_transactions WHERE request_key=$1", i.Key))
			if e != nil {
				return nil, e
			}
			if t.SKU != i.SKU || t.Quantity != i.Quantity || t.Store != i.Store {
				return nil, ErrConflict
			}
		} else if e != nil {
			return nil, e
		} else {
			inserted++
		}
		result = append(result, t)
	}
	if inserted > 0 && pending+inserted > maxPending {
		return nil, ErrBacklog
	}
	if e = tx.Commit(ctx); e != nil {
		return nil, e
	}
	return result, nil
}
func (r Postgres) Get(ctx context.Context, key string) (Transaction, error) {
	return scan(r.Pool.QueryRow(ctx, "SELECT "+columns+" FROM retail_transactions WHERE request_key=$1", key))
}
func (r Postgres) List(ctx context.Context, status string, limit, offset int) (Page, error) {
	p := Page{Items: []Transaction{}, Limit: limit, Offset: offset}
	rows, e := r.Pool.Query(ctx, "SELECT "+columns+" FROM retail_transactions WHERE ($1='' OR status=$1) ORDER BY id DESC LIMIT $2 OFFSET $3", status, limit, offset)
	if e != nil {
		return p, e
	}
	defer rows.Close()
	for rows.Next() {
		t, e := scan(rows)
		if e != nil {
			return p, e
		}
		p.Items = append(p.Items, t)
	}
	return p, rows.Err()
}
func (r Postgres) Inventory(ctx context.Context) ([]Product, error) {
	list := []Product{}
	rows, e := r.Pool.Query(ctx, "SELECT sku,name,price_minor,stock,active FROM inventory ORDER BY sku LIMIT 1000")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var p Product
		if e = rows.Scan(&p.SKU, &p.Name, &p.PriceMinor, &p.Stock, &p.Active); e != nil {
			return nil, e
		}
		list = append(list, p)
	}
	return list, rows.Err()
}
func (r Postgres) Summary(ctx context.Context) (Summary, error) {
	var s Summary
	e := r.Pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='pending'),count(*) FILTER (WHERE status='completed'),count(*) FILTER (WHERE status='rejected'),COALESCE(sum(total_minor),0)::bigint FROM retail_transactions`).Scan(&s.Pending, &s.Completed, &s.Rejected, &s.RevenueMinor)
	return s, e
}
func (r Postgres) PendingIDs(ctx context.Context, limit int) ([]int64, error) {
	rows, e := r.Pool.Query(ctx, "SELECT id FROM retail_transactions WHERE status='pending' ORDER BY id LIMIT $1", limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if e = rows.Scan(&id); e != nil {
			return nil, e
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
func (r Postgres) Process(ctx context.Context, id int64) (bool, error) {
	tx, e := r.Pool.Begin(ctx)
	if e != nil {
		return false, e
	}
	defer rollback(tx)
	// Claim only while the SQL transaction is open. Crash/cancellation rolls it back.
	t, e := scan(tx.QueryRow(ctx, "SELECT "+columns+" FROM retail_transactions WHERE id=$1 AND status='pending' FOR UPDATE SKIP LOCKED", id))
	if errors.Is(e, ErrNotFound) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	var price int64
	var stock int32
	var active bool
	e = tx.QueryRow(ctx, "SELECT price_minor,stock,active FROM inventory WHERE sku=$1 FOR UPDATE", t.SKU).Scan(&price, &stock, &active)
	reason := ""
	switch {
	case errors.Is(e, pgx.ErrNoRows):
		reason = "unknown_sku"
	case e != nil:
		return false, e
	case !active:
		reason = "inactive_sku"
	case stock < t.Quantity:
		reason = "insufficient_stock"
	}
	if reason != "" {
		if _, e = tx.Exec(ctx, "UPDATE retail_transactions SET status='rejected',reason=$2,finished_at=now() WHERE id=$1", id, reason); e != nil {
			return false, e
		}
	} else {
		total := int64(t.Quantity) * price
		tag, err := tx.Exec(ctx, "UPDATE inventory SET stock=stock-$2 WHERE sku=$1 AND stock >= $2", t.SKU, t.Quantity)
		if err != nil {
			return false, err
		}
		if tag.RowsAffected() != 1 {
			return false, fmt.Errorf("inventory invariant violation")
		}
		if _, e = tx.Exec(ctx, "INSERT INTO sales_ledger(transaction_id,sku,quantity,unit_price_minor,total_minor) VALUES($1,$2,$3,$4,$5)", id, t.SKU, t.Quantity, price, total); e != nil {
			return false, e
		}
		if _, e = tx.Exec(ctx, "UPDATE retail_transactions SET status='completed',total_minor=$2,finished_at=now() WHERE id=$1", id, total); e != nil {
			return false, e
		}
	}
	if e = tx.Commit(ctx); e != nil {
		return false, e
	}
	return true, nil
}

func rollback(tx pgx.Tx) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = tx.Rollback(ctx)
}
