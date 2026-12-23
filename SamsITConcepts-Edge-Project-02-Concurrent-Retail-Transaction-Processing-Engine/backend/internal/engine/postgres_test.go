package engine

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"sync"
	"testing"
	"time"
)

func TestPostgresIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to isolated migrated test DB (no running workers)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	db, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	r := Postgres{Pool: db}
	if e = r.Ready(ctx); e != nil {
		t.Fatal(e)
	}
	prefix := fmt.Sprintf("IT%d", time.Now().UnixNano())
	sku := prefix
	if _, e = db.Exec(ctx, "INSERT INTO inventory(sku,name,price_minor,stock) VALUES($1,'Integration synthetic',125,5)", sku); e != nil {
		t.Fatal(e)
	}
	defer func() {
		c, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_, _ = db.Exec(c, "DELETE FROM sales_ledger WHERE transaction_id IN(SELECT id FROM retail_transactions WHERE request_key LIKE $1)", prefix+"%")
		_, _ = db.Exec(c, "DELETE FROM retail_transactions WHERE request_key LIKE $1", prefix+"%")
		_, _ = db.Exec(c, "DELETE FROM inventory WHERE sku=$1", sku)
	}()
	makeInput := func(n int) Input {
		return Input{Key: fmt.Sprintf("%s-%03d", prefix, n), SKU: sku, Quantity: 1, Store: "STORE-1"}
	}
	// Concurrent same-key submissions converge to one durable ID.
	key := makeInput(0)
	results := make(chan Transaction, 8)
	errs := make(chan error, 8)
	var wg sync.WaitGroup
	for j := 0; j < 8; j++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, e := r.Submit(ctx, []Input{key}, 1000)
			if e != nil {
				errs <- e
				return
			}
			results <- v[0]
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	var id int64
	for v := range results {
		if id != 0 && id != v.ID {
			t.Fatal("duplicate ID")
		}
		id = v.ID
	}
	if id == 0 {
		t.Fatal("missing result")
	}
	bad := key
	bad.Quantity = 2
	if _, e = r.Submit(ctx, []Input{makeInput(90), bad}, 1000); !errors.Is(e, ErrConflict) {
		t.Fatalf("want conflict %v", e)
	}
	if _, e = r.Get(ctx, makeInput(90).Key); !errors.Is(e, ErrNotFound) {
		t.Fatal("batch was not atomic")
	}
	if _, e = r.Submit(ctx, []Input{makeInput(91)}, 1); !errors.Is(e, ErrBacklog) {
		t.Fatalf("admission cap %v", e)
	}
	if _, e = r.Get(ctx, makeInput(91).Key); !errors.Is(e, ErrNotFound) {
		t.Fatal("backlog rejection persisted")
	}
	// A canceled worker waiting for inventory row lock rolls back, retaining pending job.
	locker, e := db.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer rollback(locker)
	if _, e = locker.Exec(ctx, "SELECT sku FROM inventory WHERE sku=$1 FOR UPDATE", sku); e != nil {
		t.Fatal(e)
	}
	short, stop := context.WithTimeout(ctx, 120*time.Millisecond)
	_, e = r.Process(short, id)
	stop()
	if e == nil {
		t.Fatal("expected timeout on row lock")
	}
	if e = locker.Rollback(ctx); e != nil {
		t.Fatal(e)
	}
	got, e := r.Get(ctx, key.Key)
	if e != nil || got.Status != Pending {
		t.Fatalf("pending after timeout %+v %v", got, e)
	}
	var stock int
	if e = db.QueryRow(ctx, "SELECT stock FROM inventory WHERE sku=$1", sku).Scan(&stock); e != nil || stock != 5 {
		t.Fatalf("stock after cancel %d %v", stock, e)
	}
	items := []Input{}
	for j := 1; j < 20; j++ {
		items = append(items, makeInput(j))
	}
	unknown := makeInput(30)
	unknown.SKU = "NONEXISTENT-SKU"
	inactive := makeInput(31)
	inactive.SKU = "PER-002"
	items = append(items, unknown, inactive)
	rows, e := r.Submit(ctx, items, 1000)
	if e != nil {
		t.Fatal(e)
	}
	p := NewPool(Config{Workers: 8, Queue: 4, Poll: 10 * time.Millisecond, Timeout: 3 * time.Second}, r)
	wc, stopWorkers := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { p.Run(wc); close(done) }()
	defer func() { stopWorkers(); <-done }()
	waitFor(t, 6*time.Second, func() bool {
		var n int
		_ = db.QueryRow(ctx, "SELECT count(*) FROM retail_transactions WHERE request_key LIKE $1 AND status='pending'", prefix+"%").Scan(&n)
		return n == 0
	})
	var successes, rejections, ledger int
	var revenue int64
	e = db.QueryRow(ctx, `SELECT count(*) FILTER(WHERE status='completed'),count(*) FILTER(WHERE status='rejected') FROM retail_transactions WHERE request_key LIKE $1`, prefix+"%").Scan(&successes, &rejections)
	if e != nil || successes != 5 || rejections != 17 {
		t.Fatalf("expected 5/17, got %d/%d %v", successes, rejections, e)
	}
	e = db.QueryRow(ctx, "SELECT count(*),COALESCE(sum(total_minor),0)::bigint FROM sales_ledger WHERE sku=$1", sku).Scan(&ledger, &revenue)
	if e != nil || ledger != 5 || revenue != 625 {
		t.Fatalf("ledger %d revenue %d %v", ledger, revenue, e)
	}
	e = db.QueryRow(ctx, "SELECT stock FROM inventory WHERE sku=$1", sku).Scan(&stock)
	if e != nil || stock != 0 {
		t.Fatalf("stock %d %v", stock, e)
	}
	for _, pair := range []struct{ k, reason string }{{unknown.Key, "unknown_sku"}, {inactive.Key, "inactive_sku"}} {
		record, e := r.Get(ctx, pair.k)
		if e != nil || record.Reason != pair.reason {
			t.Fatalf("reject %+v %v", record, e)
		}
	}
	// A second attempt at a terminal transaction must not book a second sale.
	committed, e := r.Process(ctx, rows[0].ID)
	if e != nil || committed {
		t.Fatalf("terminal reprocess %v %v", committed, e)
	}
	t.Logf("verified 20 contenders for five units; 5 completed, 15 oversell rejections, two invalid-SKU rejections, 5 ledger rows; cancellation rollback and concurrent replay passed")
}
