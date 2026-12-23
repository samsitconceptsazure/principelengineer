package saga

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
)

const reserveCols = "order_key,sku,quantity,unit_price_minor,status,reason"

func scanReservation(r Scanner) (Reservation, error) {
	var v Reservation
	e := r.Scan(&v.OrderKey, &v.SKU, &v.Quantity, &v.Price, &v.Status, &v.Reason)
	return v, missing(e)
}
func (s Store) Products(ctx context.Context) ([]Product, error) {
	rows, e := s.DB.Query(ctx, "SELECT sku,name,category,price_minor,available,active FROM products ORDER BY sku")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	v := []Product{}
	for rows.Next() {
		var p Product
		if e = rows.Scan(&p.SKU, &p.Name, &p.Category, &p.Price, &p.Available, &p.Active); e != nil {
			return nil, e
		}
		v = append(v, p)
	}
	return v, rows.Err()
}
func (s Store) Reservation(ctx context.Context, key string) (Reservation, error) {
	if !ValidKey(key) {
		return Reservation{}, ErrInvalid
	}
	return scanReservation(s.DB.QueryRow(ctx, "SELECT "+reserveCols+" FROM reservations WHERE order_key=$1", key))
}
func (s Store) Reserve(ctx context.Context, i Intent) (Reservation, error) {
	i, e := i.Normalize()
	if e != nil {
		return Reservation{}, e
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return Reservation{}, e
	}
	defer rollback(tx)
	// Insert provisional rejected row; invisible until commit and overwritten with actual outcome.
	v, e := scanReservation(tx.QueryRow(ctx, "INSERT INTO reservations(order_key,sku,quantity,status,reason) VALUES($1,$2,$3,'rejected','pending_internal') ON CONFLICT DO NOTHING RETURNING "+reserveCols, i.OrderKey, i.SKU, i.Quantity))
	if errors.Is(e, ErrNotFound) {
		v, e = scanReservation(tx.QueryRow(ctx, "SELECT "+reserveCols+" FROM reservations WHERE order_key=$1", i.OrderKey))
		if e != nil {
			return v, e
		}
		if v.SKU != i.SKU || v.Quantity != i.Quantity {
			return v, ErrConflict
		}
		return v, tx.Commit(ctx)
	}
	if e != nil {
		return v, e
	}
	var p int64
	var a int32
	var active bool
	e = tx.QueryRow(ctx, "SELECT price_minor,available,active FROM products WHERE sku=$1 FOR UPDATE", i.SKU).Scan(&p, &a, &active)
	status, reason := "reserved", ""
	switch {
	case errors.Is(e, pgx.ErrNoRows):
		status, reason, p = "rejected", "unknown_product", 0
	case e != nil:
		return v, e
	case !active:
		status, reason = "rejected", "inactive_product"
	case a < i.Quantity:
		status, reason = "rejected", "insufficient_stock"
	default:
		tag, e := tx.Exec(ctx, "UPDATE products SET available=available-$2 WHERE sku=$1 AND available >= $2", i.SKU, i.Quantity)
		if e != nil {
			return v, e
		}
		if tag.RowsAffected() != 1 {
			return v, ErrConflict
		}
	}
	v, e = scanReservation(tx.QueryRow(ctx, "UPDATE reservations SET status=$2,reason=$3,unit_price_minor=$4,updated_at=now() WHERE order_key=$1 RETURNING "+reserveCols, i.OrderKey, status, reason, p))
	if e != nil {
		return v, e
	}
	return v, tx.Commit(ctx)
}
func (s Store) FinishReservation(ctx context.Context, key, action string) (Reservation, error) {
	if !ValidKey(key) || (action != "confirm" && action != "release") {
		return Reservation{}, ErrInvalid
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return Reservation{}, e
	}
	defer rollback(tx)
	v, e := scanReservation(tx.QueryRow(ctx, "SELECT "+reserveCols+" FROM reservations WHERE order_key=$1 FOR UPDATE", key))
	if e != nil {
		return v, e
	}
	target := "confirmed"
	if action == "release" {
		target = "released"
	}
	if v.Status == target {
		return v, tx.Commit(ctx)
	}
	if v.Status != "reserved" {
		return v, ErrConflict
	}
	if target == "released" {
		tag, e := tx.Exec(ctx, "UPDATE products SET available=available+$2 WHERE sku=$1", v.SKU, v.Quantity)
		if e != nil {
			return v, e
		}
		if tag.RowsAffected() != 1 {
			return v, ErrConflict
		}
	}
	v, e = scanReservation(tx.QueryRow(ctx, "UPDATE reservations SET status=$2,updated_at=now() WHERE order_key=$1 RETURNING "+reserveCols, key, target))
	if e != nil {
		return v, e
	}
	return v, tx.Commit(ctx)
}
