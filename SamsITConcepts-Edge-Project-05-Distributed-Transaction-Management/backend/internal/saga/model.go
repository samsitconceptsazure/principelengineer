package saga

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"regexp"
	"strings"
	"time"
)

var (
	ErrInvalid   = errors.New("invalid input")
	ErrConflict  = errors.New("payload conflict or invalid state transition")
	ErrNotFound  = errors.New("not found")
	ErrLeaseLost = errors.New("lease lost")
)
var skuRE = regexp.MustCompile("^[A-Z0-9][A-Z0-9_-]{2,31}$")
var keyRE = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_-]{7,63}$")
var idRE = regexp.MustCompile("^[a-f0-9]{32}$")

func ID() string {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic("random source unavailable")
	}
	return hex.EncodeToString(b[:])
}
func RequestID(s string) string {
	if idRE.MatchString(s) {
		return s
	}
	return ID()
}
func TokenOK(h, t string) bool {
	return t != "" && subtle.ConstantTimeCompare([]byte(h), []byte("Bearer "+t)) == 1
}
func ValidKey(k string) bool { return keyRE.MatchString(k) }

type Intent struct {
	OrderKey string `json:"order_key"`
	SKU      string `json:"sku"`
	Quantity int32  `json:"quantity"`
	Scenario string `json:"scenario"`
}

func (i Intent) Normalize() (Intent, error) {
	i.OrderKey = strings.TrimSpace(i.OrderKey)
	i.SKU = strings.ToUpper(strings.TrimSpace(i.SKU))
	if i.Scenario == "" {
		i.Scenario = "normal"
	}
	if !ValidKey(i.OrderKey) || !skuRE.MatchString(i.SKU) || i.Quantity < 1 || i.Quantity > 1000 || (i.Scenario != "normal" && i.Scenario != "payment_decline" && i.Scenario != "fulfillment_failure") {
		return i, fmt.Errorf("%w: stable key 8–64 ASCII, SKU 3–32, quantity 1–1000 and valid scenario", ErrInvalid)
	}
	return i, nil
}

type Product struct {
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	Price     int64  `json:"price_minor"`
	Available int32  `json:"available"`
	Active    bool   `json:"active"`
}
type Reservation struct {
	OrderKey string `json:"order_key"`
	SKU      string `json:"sku"`
	Quantity int32  `json:"quantity"`
	Price    int64  `json:"unit_price_minor"`
	Status   string `json:"status"`
	Reason   string `json:"reason"`
}
type ChargeRequest struct {
	OrderKey string `json:"order_key"`
	Amount   int64  `json:"amount_minor"`
	Decline  bool   `json:"decline"`
}
type Payment struct {
	OrderKey string `json:"order_key"`
	Amount   int64  `json:"amount_minor"`
	Decline  bool   `json:"requested_decline"`
	Status   string `json:"status"`
}
type Saga struct {
	OrderKey     string     `json:"order_key"`
	SKU          string     `json:"sku"`
	Quantity     int32      `json:"quantity"`
	Scenario     string     `json:"scenario"`
	State        string     `json:"state"`
	Reason       string     `json:"reason"`
	Price        int64      `json:"unit_price_minor"`
	Amount       int64      `json:"amount_minor"`
	Attempts     int        `json:"attempts"`
	StepAttempts int        `json:"step_attempts"`
	NextAttempt  time.Time  `json:"next_attempt_at"`
	LeaseToken   *string    `json:"-"`
	LeaseUntil   *time.Time `json:"lease_until"`
	RequestID    string     `json:"request_id"`
	LastError    string     `json:"last_error"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (s Saga) Terminal() bool {
	return s.State == "completed" || s.State == "rejected" || s.State == "compensated"
}

type History struct {
	ID        int64     `json:"id"`
	From      string    `json:"from_state"`
	To        string    `json:"to_state"`
	Action    string    `json:"action"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}
type Overview struct {
	Pending     int64 `json:"pending"`
	Completed   int64 `json:"completed"`
	Rejected    int64 `json:"rejected"`
	Compensated int64 `json:"compensated"`
	Retrying    int64 `json:"retrying"`
}
type Scanner interface{ Scan(...any) error }
type Store struct{ DB *pgxpool.Pool }

func Open(ctx context.Context, url string) (Store, error) {
	if url == "" {
		return Store{}, errors.New("DATABASE_URL required")
	}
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
func missing(e error) error {
	if errors.Is(e, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return e
}
func (s Store) Ready(ctx context.Context, table string) error {
	var b bool
	e := s.DB.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", table).Scan(&b)
	if e != nil {
		return e
	}
	if !b {
		return errors.New("schema unavailable")
	}
	return nil
}
