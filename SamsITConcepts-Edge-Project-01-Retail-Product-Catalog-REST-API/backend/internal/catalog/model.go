package catalog

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrNotFound  = errors.New("product not found")
	ErrDuplicate = errors.New("SKU already exists")
	ErrConflict  = errors.New("product version is stale")
	skuPattern   = regexp.MustCompile("^[A-Z0-9][A-Z0-9_-]{2,31}$")
)

type Product struct {
	ID          int64     `json:"id"`
	SKU         string    `json:"sku"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	PriceMinor  int64     `json:"price_minor"`
	Stock       int32     `json:"stock"`
	Active      bool      `json:"active"`
	Version     int64     `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
type Input struct {
	SKU         string `json:"sku"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	PriceMinor  *int64 `json:"price_minor"`
	Stock       *int32 `json:"stock"`
	Active      *bool  `json:"active"`
}
type UpdateInput struct {
	Input
	Version int64 `json:"version"`
}
type Query struct {
	Search, Category string
	Limit, Offset    int
}
type Page struct {
	Items  []Product `json:"items"`
	Total  int64     `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}
type Repository interface {
	List(context.Context, Query) (Page, error)
	Get(context.Context, int64) (Product, error)
	Create(context.Context, Input) (Product, error)
	Update(context.Context, int64, UpdateInput) (Product, error)
	Delete(context.Context, int64, int64) error
	Ready(context.Context) error
}

func (i *Input) NormalizeAndValidate() error {
	i.SKU = strings.ToUpper(strings.TrimSpace(i.SKU))
	i.Name = strings.TrimSpace(i.Name)
	i.Description = strings.TrimSpace(i.Description)
	i.Category = strings.TrimSpace(i.Category)
	if !skuPattern.MatchString(i.SKU) {
		return fmt.Errorf("sku: use 3–32 letters, numbers, hyphens or underscores")
	}
	if n := utf8.RuneCountInString(i.Name); n < 2 || n > 120 {
		return fmt.Errorf("name: use 2–120 characters")
	}
	if n := utf8.RuneCountInString(i.Description); n > 500 {
		return fmt.Errorf("description: maximum 500 characters")
	}
	if n := utf8.RuneCountInString(i.Category); n < 2 || n > 60 {
		return fmt.Errorf("category: use 2–60 characters")
	}
	if i.PriceMinor == nil || *i.PriceMinor < 0 || *i.PriceMinor > 100000000 {
		return fmt.Errorf("price_minor: required, integer 0–100000000 paise")
	}
	if i.Stock == nil || *i.Stock < 0 || *i.Stock > 1000000 {
		return fmt.Errorf("stock: required, integer 0–1000000")
	}
	if i.Active == nil {
		return fmt.Errorf("active: boolean required")
	}
	return nil
}
