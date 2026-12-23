package saga

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"time"
)

const cols = "order_key,sku,quantity,scenario,state,reason,unit_price_minor,amount_minor,attempts,step_attempts,next_attempt_at,lease_token,lease_until,request_id,last_error,created_at,updated_at"

func scanSaga(r Scanner) (Saga, error) {
	var v Saga
	e := r.Scan(&v.OrderKey, &v.SKU, &v.Quantity, &v.Scenario, &v.State, &v.Reason, &v.Price, &v.Amount, &v.Attempts, &v.StepAttempts, &v.NextAttempt, &v.LeaseToken, &v.LeaseUntil, &v.RequestID, &v.LastError, &v.CreatedAt, &v.UpdatedAt)
	return v, missing(e)
}
func history(ctx context.Context, tx pgx.Tx, k, from, to, action, detail string) error {
	_, e := tx.Exec(ctx, "INSERT INTO saga_history(order_key,from_state,to_state,action,detail) VALUES($1,$2,$3,$4,$5)", k, from, to, action, detail)
	return e
}
func (s Store) Create(ctx context.Context, i Intent, rid string) (Saga, error) {
	i, e := i.Normalize()
	if e != nil {
		return Saga{}, e
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return Saga{}, e
	}
	defer rollback(tx)
	v, e := scanSaga(tx.QueryRow(ctx, "INSERT INTO sagas(order_key,sku,quantity,scenario,request_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING RETURNING "+cols, i.OrderKey, i.SKU, i.Quantity, i.Scenario, RequestID(rid)))
	if errors.Is(e, ErrNotFound) {
		v, e = scanSaga(tx.QueryRow(ctx, "SELECT "+cols+" FROM sagas WHERE order_key=$1", i.OrderKey))
		if e != nil {
			return v, e
		}
		if v.SKU != i.SKU || v.Quantity != i.Quantity || v.Scenario != i.Scenario {
			return v, ErrConflict
		}
		return v, tx.Commit(ctx)
	}
	if e != nil {
		return v, e
	}
	if e = history(ctx, tx, v.OrderKey, "", "reserve_pending", "accepted", "durable intent"); e != nil {
		return v, e
	}
	return v, tx.Commit(ctx)
}
func (s Store) Get(ctx context.Context, k string) (Saga, error) {
	if !ValidKey(k) {
		return Saga{}, ErrInvalid
	}
	return scanSaga(s.DB.QueryRow(ctx, "SELECT "+cols+" FROM sagas WHERE order_key=$1", k))
}
func (s Store) List(ctx context.Context, state string) ([]Saga, error) {
	if state != "" && !validState(state) {
		return nil, ErrInvalid
	}
	rows, e := s.DB.Query(ctx, "SELECT "+cols+" FROM sagas WHERE ($1='' OR state=$1) ORDER BY created_at DESC,order_key LIMIT 100", state)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Saga{}
	for rows.Next() {
		v, e := scanSaga(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s Store) History(ctx context.Context, k string) ([]History, error) {
	if !ValidKey(k) {
		return nil, ErrInvalid
	}
	rows, e := s.DB.Query(ctx, "SELECT id,from_state,to_state,action,detail,created_at FROM saga_history WHERE order_key=$1 ORDER BY id DESC LIMIT 100", k)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []History{}
	for rows.Next() {
		var h History
		if e = rows.Scan(&h.ID, &h.From, &h.To, &h.Action, &h.Detail, &h.CreatedAt); e != nil {
			return nil, e
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
func (s Store) Overview(ctx context.Context) (Overview, error) {
	var o Overview
	e := s.DB.QueryRow(ctx, "SELECT count(*) FILTER (WHERE state NOT IN('completed','rejected','compensated')),count(*) FILTER (WHERE state='completed'),count(*) FILTER (WHERE state='rejected'),count(*) FILTER (WHERE state='compensated'),count(*) FILTER (WHERE last_error<>'') FROM sagas").Scan(&o.Pending, &o.Completed, &o.Rejected, &o.Compensated, &o.Retrying)
	return o, e
}
func validState(x string) bool {
	switch x {
	case "reserve_pending", "charge_pending", "confirm_pending", "refund_pending", "release_pending", "completed", "rejected", "compensated":
		return true
	}
	return false
}
func (s Store) Claim(ctx context.Context, lease time.Duration) (Saga, error) {
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return Saga{}, e
	}
	defer rollback(tx)
	v, e := scanSaga(tx.QueryRow(ctx, "UPDATE sagas SET lease_token=$1,lease_until=now()+($2::bigint * interval '1 millisecond'),attempts=attempts+1,step_attempts=step_attempts+1,updated_at=now() WHERE order_key=(SELECT order_key FROM sagas WHERE state NOT IN('completed','rejected','compensated') AND next_attempt_at<=now() AND (lease_until IS NULL OR lease_until<=now()) ORDER BY next_attempt_at,created_at,order_key LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING "+cols, ID(), lease.Milliseconds()))
	if e != nil {
		return v, e
	}
	if e = history(ctx, tx, v.OrderKey, v.State, v.State, "claimed", "worker acquired lease"); e != nil {
		return v, e
	}
	return v, tx.Commit(ctx)
}
func allowed(from, to string) bool {
	switch from {
	case "reserve_pending":
		return to == "charge_pending" || to == "rejected"
	case "charge_pending":
		return to == "confirm_pending" || to == "refund_pending" || to == "release_pending"
	case "confirm_pending":
		return to == "completed"
	case "refund_pending":
		return to == "release_pending"
	case "release_pending":
		return to == "compensated"
	}
	return false
}
func (s Store) Advance(ctx context.Context, v Saga, to, reason, action string, price int64) error {
	if v.LeaseToken == nil || !allowed(v.State, to) || price < 0 || price > 100000000 {
		return ErrInvalid
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return e
	}
	defer rollback(tx)
	tag, e := tx.Exec(ctx, "UPDATE sagas SET state=$3,reason=$4,unit_price_minor=$5::bigint,amount_minor=$5::bigint*quantity,step_attempts=0,last_error='',next_attempt_at=now(),lease_token=NULL,lease_until=NULL,updated_at=now() WHERE order_key=$1 AND lease_token=$2 AND state=$6 AND lease_until>now()", v.OrderKey, *v.LeaseToken, to, reason, price, v.State)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return ErrLeaseLost
	}
	if e = history(ctx, tx, v.OrderKey, v.State, to, action, reason); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s Store) Retry(ctx context.Context, v Saga, detail string, delay time.Duration) error {
	if v.LeaseToken == nil {
		return ErrLeaseLost
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return e
	}
	defer rollback(tx)
	tag, e := tx.Exec(ctx, "UPDATE sagas SET last_error=$3,next_attempt_at=now()+($4::bigint*interval '1 millisecond'),lease_token=NULL,lease_until=NULL,updated_at=now() WHERE order_key=$1 AND lease_token=$2 AND state=$5 AND lease_until>now()", v.OrderKey, *v.LeaseToken, detail, delay.Milliseconds(), v.State)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return ErrLeaseLost
	}
	if e = history(ctx, tx, v.OrderKey, v.State, v.State, "retry_scheduled", detail); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
