package saga

import (
	"context"
	"errors"
)

const payCols = "order_key,amount_minor,requested_decline,status"

func scanPayment(r Scanner) (Payment, error) {
	var p Payment
	e := r.Scan(&p.OrderKey, &p.Amount, &p.Decline, &p.Status)
	return p, missing(e)
}
func (s Store) Payment(ctx context.Context, key string) (Payment, error) {
	if !ValidKey(key) {
		return Payment{}, ErrInvalid
	}
	return scanPayment(s.DB.QueryRow(ctx, "SELECT "+payCols+" FROM payments WHERE order_key=$1", key))
}
func (s Store) Charge(ctx context.Context, r ChargeRequest) (Payment, error) {
	if !ValidKey(r.OrderKey) || r.Amount < 1 || r.Amount > 100000000000 {
		return Payment{}, ErrInvalid
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return Payment{}, e
	}
	defer rollback(tx)
	state := "charged"
	if r.Decline {
		state = "declined"
	}
	p, e := scanPayment(tx.QueryRow(ctx, "INSERT INTO payments(order_key,amount_minor,requested_decline,status) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING RETURNING "+payCols, r.OrderKey, r.Amount, r.Decline, state))
	if errors.Is(e, ErrNotFound) {
		p, e = scanPayment(tx.QueryRow(ctx, "SELECT "+payCols+" FROM payments WHERE order_key=$1", r.OrderKey))
		if e != nil {
			return p, e
		}
		if p.Amount != r.Amount || p.Decline != r.Decline {
			return p, ErrConflict
		}
		return p, tx.Commit(ctx)
	}
	if e != nil {
		return p, e
	}
	if state == "charged" {
		if _, e = tx.Exec(ctx, "INSERT INTO ledger(order_key,operation,amount_minor) VALUES($1,'charge',$2)", p.OrderKey, p.Amount); e != nil {
			return p, e
		}
	}
	return p, tx.Commit(ctx)
}
func (s Store) Refund(ctx context.Context, key string) (Payment, error) {
	if !ValidKey(key) {
		return Payment{}, ErrInvalid
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return Payment{}, e
	}
	defer rollback(tx)
	p, e := scanPayment(tx.QueryRow(ctx, "SELECT "+payCols+" FROM payments WHERE order_key=$1 FOR UPDATE", key))
	if e != nil {
		return p, e
	}
	if p.Status == "refunded" {
		return p, tx.Commit(ctx)
	}
	if p.Status != "charged" {
		return p, ErrConflict
	}
	if _, e = tx.Exec(ctx, "INSERT INTO ledger(order_key,operation,amount_minor) VALUES($1,'refund',$2)", key, p.Amount); e != nil {
		return p, e
	}
	p, e = scanPayment(tx.QueryRow(ctx, "UPDATE payments SET status='refunded',updated_at=now() WHERE order_key=$1 RETURNING "+payCols, key))
	if e != nil {
		return p, e
	}
	return p, tx.Commit(ctx)
}
