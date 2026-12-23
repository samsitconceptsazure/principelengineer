package retail

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	Created   = "retail.order.created"
	Completed = "retail.order.completed"
	Rejected  = "retail.order.rejected"
	Failed    = "retail.order.failed"
	DLQ       = "retail.order.dlq"
	Stream    = "RETAIL_EVENTS"
	Durable   = "RETAIL_ORDER_WORKER"
)

var (
	ErrInvalid  = errors.New("invalid input")
	ErrConflict = errors.New("order key payload mismatch or order not failed")
	ErrNotFound = errors.New("not found")
	ErrRetry    = errors.New("retry event")
	skuRE       = regexp.MustCompile("^[A-Z0-9][A-Z0-9_-]{2,31}$")
	keyRE       = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_-]{7,63}$")
	idRE        = regexp.MustCompile("^[a-f0-9]{32}$")
)

type Intent struct {
	OrderKey string `json:"order_key"`
	SKU      string `json:"sku"`
	Quantity int32  `json:"quantity"`
}

func (i Intent) Normalize() (Intent, error) {
	i.SKU = strings.ToUpper(strings.TrimSpace(i.SKU))
	i.OrderKey = strings.TrimSpace(i.OrderKey)
	if !skuRE.MatchString(i.SKU) || !keyRE.MatchString(i.OrderKey) || i.Quantity < 1 || i.Quantity > 1000 {
		return i, fmt.Errorf("%w: key 8–64 ASCII, SKU 3–32 ASCII, quantity 1–1000", ErrInvalid)
	}
	return i, nil
}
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
func EqualToken(h, t string) bool {
	return t != "" && subtle.ConstantTimeCompare([]byte(h), []byte("Bearer "+t)) == 1
}

type Product struct {
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	Price     int64  `json:"price_minor"`
	Available int32  `json:"available"`
	Active    bool   `json:"active"`
}
type Order struct {
	OrderKey   string    `json:"order_key"`
	SKU        string    `json:"sku"`
	Quantity   int32     `json:"quantity"`
	Status     string    `json:"status"`
	Reason     string    `json:"reason"`
	UnitPrice  int64     `json:"unit_price_minor"`
	Total      int64     `json:"total_minor"`
	EventID    string    `json:"current_event_id"`
	Generation int       `json:"generation"`
	RequestID  string    `json:"request_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
type Event struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	Version       int       `json:"version"`
	OccurredAt    time.Time `json:"occurred_at"`
	OrderKey      string    `json:"order_key"`
	SKU           string    `json:"sku"`
	Quantity      int32     `json:"quantity"`
	Generation    int       `json:"generation"`
	RequestID     string    `json:"request_id"`
	Status        string    `json:"status,omitempty"`
	Reason        string    `json:"reason,omitempty"`
	Total         int64     `json:"total_minor,omitempty"`
	SourceEventID string    `json:"source_event_id,omitempty"`
}

func eventFor(o Order, typ string) Event {
	e := Event{EventID: ID(), EventType: typ, Version: 1, OccurredAt: time.Now().UTC(), OrderKey: o.OrderKey, SKU: o.SKU, Quantity: o.Quantity, Generation: o.Generation, RequestID: o.RequestID, Status: o.Status, Reason: o.Reason, Total: o.Total, SourceEventID: o.EventID}
	if typ == Created {
		e.EventID = o.EventID
		e.SourceEventID = ""
	}
	return e
}
func ParseCreated(raw []byte) (Event, error) {
	var e Event
	if len(raw) > 16384 {
		return e, ErrInvalid
	}
	if err := json.Unmarshal(raw, &e); err != nil {
		return e, ErrInvalid
	}
	i, err := (Intent{e.OrderKey, e.SKU, e.Quantity}).Normalize()
	if err != nil || i.SKU != e.SKU || i.OrderKey != e.OrderKey || e.Version != 1 || e.EventType != Created || !idRE.MatchString(e.EventID) || !idRE.MatchString(e.RequestID) || e.Generation < 1 || e.OccurredAt.IsZero() || e.Status != "queued" || e.Reason != "" || e.Total != 0 || e.SourceEventID != "" {
		return e, ErrInvalid
	}
	return e, nil
}

type Outbox struct {
	EventID     string          `json:"event_id"`
	EventType   string          `json:"event_type"`
	OrderKey    string          `json:"order_key"`
	Payload     json.RawMessage `json:"payload"`
	CreatedAt   time.Time       `json:"created_at"`
	PublishedAt *time.Time      `json:"published_at"`
}
type DeadLetter struct {
	DeadID     string    `json:"dead_id"`
	EventID    string    `json:"event_id"`
	OrderKey   string    `json:"order_key"`
	Reason     string    `json:"reason"`
	Deliveries int64     `json:"deliveries"`
	CreatedAt  time.Time `json:"created_at"`
}
type Overview struct {
	Queued          int64 `json:"queued"`
	Completed       int64 `json:"completed"`
	Rejected        int64 `json:"rejected"`
	Failed          int64 `json:"failed"`
	OutboxPending   int64 `json:"outbox_pending"`
	OutboxPublished int64 `json:"outbox_published"`
	InboxProcessed  int64 `json:"inbox_processed"`
	DeadLetters     int64 `json:"dead_letters"`
}
