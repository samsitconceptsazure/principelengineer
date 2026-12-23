package engine

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	Pending   = "pending"
	Completed = "completed"
	Rejected  = "rejected"
)

var (
	ErrNotFound = errors.New("transaction not found")
	ErrConflict = errors.New("key already used for a different transaction")
	ErrBacklog  = errors.New("pending backlog limit reached")
	skuRE       = regexp.MustCompile("^[A-Z0-9][A-Z0-9_-]{2,31}$")
	keyRE       = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_-]{7,63}$")
	storeRE     = regexp.MustCompile("^[A-Z0-9][A-Z0-9_-]{1,31}$")
)

type Input struct {
	Key      string `json:"key"`
	SKU      string `json:"sku"`
	Quantity int32  `json:"quantity"`
	Store    string `json:"store"`
}

func (i *Input) Validate() error {
	i.Key = strings.TrimSpace(i.Key)
	i.SKU = strings.ToUpper(strings.TrimSpace(i.SKU))
	i.Store = strings.ToUpper(strings.TrimSpace(i.Store))
	if !keyRE.MatchString(i.Key) {
		return fmt.Errorf("key must have 8–64 letters, numbers, underscores or hyphens")
	}
	if !skuRE.MatchString(i.SKU) {
		return fmt.Errorf("sku must have 3–32 letters, numbers, underscores or hyphens")
	}
	if !storeRE.MatchString(i.Store) {
		return fmt.Errorf("store must have 2–32 letters, numbers, underscores or hyphens")
	}
	if i.Quantity < 1 || i.Quantity > 1000 {
		return fmt.Errorf("quantity must be between 1 and 1000")
	}
	return nil
}
func ValidateBatch(items []Input) error {
	if len(items) == 0 || len(items) > 100 {
		return fmt.Errorf("batch must contain 1–100 transactions")
	}
	keys := map[string]bool{}
	for n := range items {
		if err := items[n].Validate(); err != nil {
			return fmt.Errorf("item %d: %w", n+1, err)
		}
		if keys[items[n].Key] {
			return fmt.Errorf("duplicate key within batch: %s", items[n].Key)
		}
		keys[items[n].Key] = true
	}
	return nil
}

type Transaction struct {
	ID int64 `json:"id"`
	Input
	Status     string     `json:"status"`
	Reason     string     `json:"reason"`
	TotalMinor int64      `json:"total_minor"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at"`
}
type Product struct {
	SKU        string `json:"sku"`
	Name       string `json:"name"`
	PriceMinor int64  `json:"price_minor"`
	Stock      int32  `json:"stock"`
	Active     bool   `json:"active"`
}
type Summary struct {
	Pending      int64 `json:"pending"`
	Completed    int64 `json:"completed"`
	Rejected     int64 `json:"rejected"`
	RevenueMinor int64 `json:"revenue_minor"`
}
type Page struct {
	Items  []Transaction `json:"items"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
}
type Processor interface {
	PendingIDs(context.Context, int) ([]int64, error)
	// A true result means this call committed a terminal decision; false means no pending row was claimed.
	Process(context.Context, int64) (bool, error)
}
type Store interface {
	Processor
	Submit(context.Context, []Input, int) ([]Transaction, error)
	Get(context.Context, string) (Transaction, error)
	List(context.Context, string, int, int) (Page, error)
	Inventory(context.Context) ([]Product, error)
	Summary(context.Context) (Summary, error)
	Ready(context.Context) error
}
