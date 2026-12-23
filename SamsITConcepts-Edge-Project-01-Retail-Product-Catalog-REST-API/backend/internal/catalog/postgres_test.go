package catalog

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"testing"
	"time"
)

func TestPostgresIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to a migrated lab database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	r := Postgres{Pool: pool}
	if e = r.Ready(ctx); e != nil {
		t.Fatal(e)
	}
	i := validInput()
	i.SKU = fmt.Sprintf("TEST-%d", time.Now().UnixNano())
	if e = i.NormalizeAndValidate(); e != nil {
		t.Fatal(e)
	}
	p, e := r.Create(ctx, i)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Exec(context.Background(), "DELETE FROM products WHERE id=$1", p.ID)
	if _, e = r.Create(ctx, i); !errors.Is(e, ErrDuplicate) {
		t.Fatalf("duplicate: %v", e)
	}
	got, e := r.Get(ctx, p.ID)
	if e != nil || got.SKU != i.SKU || got.Version != 1 {
		t.Fatalf("get: %+v %v", got, e)
	}
	page, e := r.List(ctx, Query{Search: i.SKU, Category: i.Category, Limit: 10})
	if e != nil || page.Total != 1 || len(page.Items) != 1 {
		t.Fatalf("list %+v %v", page, e)
	}
	// Concurrent writes use the same version; only one can win.
	results := make(chan error, 2)
	for j := 0; j < 2; j++ {
		go func() { _, e := r.Update(ctx, p.ID, UpdateInput{Input: i, Version: 1}); results <- e }()
	}
	a, b := <-results, <-results
	if !((a == nil && errors.Is(b, ErrConflict)) || (b == nil && errors.Is(a, ErrConflict))) {
		t.Fatalf("want one successful write and one conflict: %v %v", a, b)
	}
	if e = r.Delete(ctx, p.ID, 1); !errors.Is(e, ErrConflict) {
		t.Fatalf("stale delete: %v", e)
	}
	if e = r.Delete(ctx, p.ID, 2); e != nil {
		t.Fatal(e)
	}
	if _, e = r.Get(ctx, p.ID); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
}
