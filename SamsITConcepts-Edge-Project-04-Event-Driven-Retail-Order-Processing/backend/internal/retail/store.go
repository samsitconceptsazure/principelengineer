package retail

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type Store struct{ DB *pgxpool.Pool }

func Open(ctx context.Context, url string) (Store, error) {
	cfg, e := pgxpool.ParseConfig(url)
	if e != nil {
		return Store{}, errors.New("invalid DATABASE_URL")
	}
	cfg.MaxConns = 16
	cfg.ConnConfig.ConnectTimeout = 3 * time.Second
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	return Store{db}, e
}
func rollback(tx pgx.Tx) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = tx.Rollback(ctx)
}

type scanner interface{ Scan(...any) error }

const columns = "order_key,sku,quantity,status,reason,unit_price_minor,total_minor,current_event_id,generation,request_id,created_at,updated_at"

func scanOrder(r scanner) (Order, error) {
	var o Order
	e := r.Scan(&o.OrderKey, &o.SKU, &o.Quantity, &o.Status, &o.Reason, &o.UnitPrice, &o.Total, &o.EventID, &o.Generation, &o.RequestID, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(e, pgx.ErrNoRows) {
		e = ErrNotFound
	}
	return o, e
}
func insertEvent(ctx context.Context, tx pgx.Tx, e Event) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "INSERT INTO outbox(event_id,event_type,order_key,payload) VALUES($1,$2,$3,$4)", e.EventID, e.EventType, e.OrderKey, b)
	return err
}
func (s Store) Create(ctx context.Context, i Intent, requestID string) (Order, error) {
	i, e := i.Normalize()
	if e != nil {
		return Order{}, e
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return Order{}, e
	}
	defer rollback(tx)
	o, e := scanOrder(tx.QueryRow(ctx, "INSERT INTO orders(order_key,sku,quantity,current_event_id,request_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT(order_key) DO NOTHING RETURNING "+columns, i.OrderKey, i.SKU, i.Quantity, ID(), RequestID(requestID)))
	if errors.Is(e, ErrNotFound) {
		o, e = scanOrder(tx.QueryRow(ctx, "SELECT "+columns+" FROM orders WHERE order_key=$1", i.OrderKey))
		if e != nil {
			return o, e
		}
		if o.SKU != i.SKU || o.Quantity != i.Quantity {
			return o, ErrConflict
		}
		return o, tx.Commit(ctx)
	}
	if e != nil {
		return o, e
	}
	if e = insertEvent(ctx, tx, eventFor(o, Created)); e != nil {
		return o, e
	}
	return o, tx.Commit(ctx)
}
func (s Store) Get(ctx context.Context, k string) (Order, error) {
	if !keyRE.MatchString(k) {
		return Order{}, ErrInvalid
	}
	return scanOrder(s.DB.QueryRow(ctx, "SELECT "+columns+" FROM orders WHERE order_key=$1", k))
}
func (s Store) Replay(ctx context.Context, k, requestID string) (Order, error) {
	if !keyRE.MatchString(k) {
		return Order{}, ErrInvalid
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return Order{}, e
	}
	defer rollback(tx)
	o, e := scanOrder(tx.QueryRow(ctx, "SELECT "+columns+" FROM orders WHERE order_key=$1 FOR UPDATE", k))
	if e != nil {
		return o, e
	}
	if o.Status != "failed" {
		return o, ErrConflict
	}
	o, e = scanOrder(tx.QueryRow(ctx, "UPDATE orders SET status='queued',reason='',unit_price_minor=0,total_minor=0,current_event_id=$2,generation=generation+1,request_id=$3,updated_at=now() WHERE order_key=$1 RETURNING "+columns, k, ID(), RequestID(requestID)))
	if e != nil {
		return o, e
	}
	if e = insertEvent(ctx, tx, eventFor(o, Created)); e != nil {
		return o, e
	}
	return o, tx.Commit(ctx)
}
func (s Store) Products(ctx context.Context) ([]Product, error) {
	rows, e := s.DB.Query(ctx, "SELECT sku,name,category,price_minor,available,active FROM products ORDER BY sku")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Product{}
	for rows.Next() {
		var p Product
		if e = rows.Scan(&p.SKU, &p.Name, &p.Category, &p.Price, &p.Available, &p.Active); e != nil {
			return nil, e
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
func (s Store) Orders(ctx context.Context, status string) ([]Order, error) {
	if status != "" && status != "queued" && status != "completed" && status != "rejected" && status != "failed" {
		return nil, ErrInvalid
	}
	rows, e := s.DB.Query(ctx, "SELECT "+columns+" FROM orders WHERE ($1='' OR status=$1) ORDER BY created_at DESC,order_key LIMIT 100", status)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Order{}
	for rows.Next() {
		o, e := scanOrder(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, o)
	}
	return out, rows.Err()
}
func (s Store) Events(ctx context.Context) ([]Outbox, error) {
	rows, e := s.DB.Query(ctx, "SELECT event_id,event_type,order_key,payload,created_at,published_at FROM outbox ORDER BY created_at DESC,event_id LIMIT 100")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Outbox{}
	for rows.Next() {
		var o Outbox
		if e = rows.Scan(&o.EventID, &o.EventType, &o.OrderKey, &o.Payload, &o.CreatedAt, &o.PublishedAt); e != nil {
			return nil, e
		}
		out = append(out, o)
	}
	return out, rows.Err()
}
func (s Store) Dead(ctx context.Context) ([]DeadLetter, error) {
	rows, e := s.DB.Query(ctx, "SELECT dead_id,event_id,order_key,reason,deliveries,created_at FROM dead_letters ORDER BY created_at DESC LIMIT 100")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []DeadLetter{}
	for rows.Next() {
		var d DeadLetter
		if e = rows.Scan(&d.DeadID, &d.EventID, &d.OrderKey, &d.Reason, &d.Deliveries, &d.CreatedAt); e != nil {
			return nil, e
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
func (s Store) Overview(ctx context.Context) (Overview, error) {
	var o Overview
	e := s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM orders WHERE status='queued'),(SELECT count(*) FROM orders WHERE status='completed'),(SELECT count(*) FROM orders WHERE status='rejected'),(SELECT count(*) FROM orders WHERE status='failed'),(SELECT count(*) FROM outbox WHERE published_at IS NULL),(SELECT count(*) FROM outbox WHERE published_at IS NOT NULL),(SELECT count(*) FROM inbox),(SELECT count(*) FROM dead_letters)`).Scan(&o.Queued, &o.Completed, &o.Rejected, &o.Failed, &o.OutboxPending, &o.OutboxPublished, &o.InboxProcessed, &o.DeadLetters)
	return o, e
}
func (s Store) Ready(ctx context.Context) error {
	var b bool
	e := s.DB.QueryRow(ctx, "SELECT to_regclass('orders') IS NOT NULL AND to_regclass('outbox') IS NOT NULL AND to_regclass('products') IS NOT NULL AND to_regclass('inbox') IS NOT NULL AND to_regclass('dead_letters') IS NOT NULL").Scan(&b)
	if e != nil {
		return e
	}
	if !b {
		return errors.New("schema not ready")
	}
	return nil
}

// Publisher claims one pending row and keeps its lock until broker acknowledgement and DB mark.
// Bounded external call; crash after ack before commit can republish. Stable event ID and inbox protect effects.
func (s Store) PublishOne(ctx context.Context, publish func(context.Context, Outbox) error) (bool, error) {
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return false, e
	}
	defer rollback(tx)
	var o Outbox
	e = tx.QueryRow(ctx, "SELECT event_id,event_type,order_key,payload,created_at FROM outbox WHERE published_at IS NULL ORDER BY created_at,event_id LIMIT 1 FOR UPDATE SKIP LOCKED").Scan(&o.EventID, &o.EventType, &o.OrderKey, &o.Payload, &o.CreatedAt)
	if errors.Is(e, pgx.ErrNoRows) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	call, cancel := context.WithTimeout(ctx, 2*time.Second)
	e = publish(call, o)
	cancel()
	if e != nil {
		return false, e
	}
	if _, e = tx.Exec(ctx, "UPDATE outbox SET published_at=now() WHERE event_id=$1", o.EventID); e != nil {
		return false, e
	}
	return true, tx.Commit(ctx)
}

type Faults struct {
	TransientSKU      string
	TransientAttempts uint64
	PermanentSKU      string
	MaxAttempts       uint64
}

func (f Faults) failure(e Event, delivery uint64) bool {
	return e.SKU == f.PermanentSKU || (e.SKU == f.TransientSKU && delivery <= f.TransientAttempts)
}
func (s Store) Process(ctx context.Context, raw []byte, delivery uint64, f Faults) (string, error) {
	if delivery < 1 {
		delivery = 1
	}
	e, err := ParseCreated(raw)
	if err != nil {
		return s.quarantine(ctx, raw, "invalid_event", delivery)
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer rollback(tx)
	o, err := scanOrder(tx.QueryRow(ctx, "SELECT "+columns+" FROM orders WHERE order_key=$1 FOR UPDATE", e.OrderKey))
	if errors.Is(err, ErrNotFound) {
		rollback(tx)
		return s.quarantine(ctx, raw, "unknown_order", delivery)
	}
	if err != nil {
		return "", err
	}
	var already bool
	if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM inbox WHERE event_id=$1 AND order_key=$2)", e.EventID, e.OrderKey).Scan(&already); err != nil {
		return "", err
	}
	if already {
		return "duplicate", tx.Commit(ctx)
	}
	if o.EventID != e.EventID || o.SKU != e.SKU || o.Quantity != e.Quantity || o.Generation != e.Generation || o.RequestID != e.RequestID || o.Status != "queued" {
		rollback(tx)
		return s.quarantine(ctx, raw, "stale_or_mismatched_event", delivery)
	}
	max := f.MaxAttempts
	if max == 0 {
		max = 3
	}
	if f.failure(e, delivery) && delivery < max {
		return "", ErrRetry
	}
	status, reason, price, total := "completed", "", int64(0), int64(0)
	if f.failure(e, delivery) {
		status = "failed"
		reason = "retry_budget_exhausted"
	} else {
		var available int32
		var active bool
		err = tx.QueryRow(ctx, "SELECT price_minor,available,active FROM products WHERE sku=$1 FOR UPDATE", e.SKU).Scan(&price, &available, &active)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			status, reason, price = "rejected", "unknown_product", 0
		case err != nil:
			return "", err
		case !active:
			status, reason = "rejected", "inactive_product"
		case available < e.Quantity:
			status, reason = "rejected", "insufficient_stock"
		default:
			tag, x := tx.Exec(ctx, "UPDATE products SET available=available-$2 WHERE sku=$1 AND available >= $2", e.SKU, e.Quantity)
			if x != nil {
				return "", x
			}
			if tag.RowsAffected() != 1 {
				return "", fmt.Errorf("stock invariant violated")
			}
			total = price * int64(e.Quantity)
		}
	}
	o, err = scanOrder(tx.QueryRow(ctx, "UPDATE orders SET status=$2,reason=$3,unit_price_minor=$4,total_minor=$5,updated_at=now() WHERE order_key=$1 RETURNING "+columns, o.OrderKey, status, reason, price, total))
	if err != nil {
		return "", err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO inbox(event_id,order_key,outcome) VALUES($1,$2,$3)", e.EventID, o.OrderKey, status); err != nil {
		return "", err
	}
	typ := Completed
	if status == "rejected" {
		typ = Rejected
	}
	if status == "failed" {
		typ = Failed
	}
	if err = insertEvent(ctx, tx, eventFor(o, typ)); err != nil {
		return "", err
	}
	if status == "failed" {
		if _, err = tx.Exec(ctx, "INSERT INTO dead_letters(dead_id,event_id,order_key,reason,deliveries) VALUES($1,$1,$2,$3,$4)", e.EventID, o.OrderKey, reason, delivery); err != nil {
			return "", err
		}
		if err = insertEvent(ctx, tx, eventFor(o, DLQ)); err != nil {
			return "", err
		}
	}
	return status, tx.Commit(ctx)
}

// Malformed or unrelated messages are quarantined without changing any real order.
// Hash-based identity keeps redelivered invalid payloads from multiplying DLQ records.
func (s Store) quarantine(ctx context.Context, raw []byte, reason string, delivery uint64) (string, error) {
	sum := sha256.Sum256(raw)
	id := "invalid-" + hex.EncodeToString(sum[:])
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer rollback(tx)
	tag, err := tx.Exec(ctx, "INSERT INTO dead_letters(dead_id,reason,deliveries) VALUES($1,$2,$3) ON CONFLICT DO NOTHING", id, reason, delivery)
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() == 1 {
		e := Event{EventID: ID(), EventType: DLQ, Version: 1, OccurredAt: time.Now().UTC(), Status: "failed", Reason: reason, SourceEventID: id, RequestID: ID()}
		if err = insertEvent(ctx, tx, e); err != nil {
			return "", err
		}
	}
	return "quarantined", tx.Commit(ctx)
}
