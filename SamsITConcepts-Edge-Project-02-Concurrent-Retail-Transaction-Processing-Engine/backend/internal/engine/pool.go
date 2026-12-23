package engine

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

type Config struct {
	Workers, Queue int
	Poll, Timeout  time.Duration
}
type Metrics struct {
	Workers       int    `json:"workers"`
	QueueCapacity int    `json:"queue_capacity"`
	Queued        int    `json:"queued"`
	Scheduled     int    `json:"scheduled"`
	Active        int    `json:"active"`
	PeakActive    int    `json:"peak_active"`
	Attempts      uint64 `json:"attempts"`
	Decisions     uint64 `json:"decisions"`
	NoClaim       uint64 `json:"no_claim"`
	Errors        uint64 `json:"errors"`
	Running       bool   `json:"running"`
}
type Pool struct {
	cfg       Config
	repo      Processor
	jobs      chan int64
	wake      chan struct{}
	mu        sync.Mutex
	scheduled map[int64]bool
	metrics   Metrics
}

func NewPool(cfg Config, repo Processor) *Pool {
	if cfg.Workers < 1 || cfg.Workers > 32 || cfg.Queue < 1 || cfg.Queue > 256 || cfg.Poll <= 0 || cfg.Timeout <= 0 {
		panic("invalid pool config")
	}
	return &Pool{cfg: cfg, repo: repo, jobs: make(chan int64, cfg.Queue), wake: make(chan struct{}, 1), scheduled: make(map[int64]bool), metrics: Metrics{Workers: cfg.Workers, QueueCapacity: cfg.Queue}}
}

// Wake is a non-blocking coalescing hint. PostgreSQL, not this channel, is the durable queue.
func (p *Pool) Wake() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}
func (p *Pool) Metrics() Metrics {
	p.mu.Lock()
	defer p.mu.Unlock()
	m := p.metrics
	m.Queued = len(p.jobs)
	m.Scheduled = len(p.scheduled)
	return m
}
func (p *Pool) recordError(op string, e error) {
	p.mu.Lock()
	p.metrics.Errors++
	p.mu.Unlock()
	slog.Warn("engine_operation_failed", "operation", op, "error_type", fmt.Sprintf("%T", e))
}
func (p *Pool) dispatch(ctx context.Context) {
	qctx, cancel := context.WithTimeout(ctx, p.cfg.Timeout)
	ids, e := p.repo.PendingIDs(qctx, p.cfg.Queue+p.cfg.Workers)
	cancel()
	if e != nil {
		if ctx.Err() == nil {
			p.recordError("scan_pending", e)
		}
		return
	}
	for _, id := range ids {
		if ctx.Err() != nil {
			return
		}
		p.mu.Lock()
		if p.scheduled[id] {
			p.mu.Unlock()
			continue
		}
		// Mark before send so an immediately running worker cannot race the map insertion.
		p.scheduled[id] = true
		select {
		case p.jobs <- id:
			p.mu.Unlock()
		default:
			delete(p.scheduled, id)
			p.mu.Unlock()
			return
		}
	}
}
func (p *Pool) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case id, ok := <-p.jobs:
			if !ok {
				return
			}
			if ctx.Err() != nil {
				return
			}
			p.mu.Lock()
			p.metrics.Active++
			p.metrics.Attempts++
			if p.metrics.Active > p.metrics.PeakActive {
				p.metrics.PeakActive = p.metrics.Active
			}
			p.mu.Unlock()
			jobctx, cancel := context.WithTimeout(ctx, p.cfg.Timeout)
			terminal, e := p.repo.Process(jobctx, id)
			cancel()
			p.mu.Lock()
			p.metrics.Active--
			delete(p.scheduled, id)
			if terminal {
				p.metrics.Decisions++
			} else if e == nil {
				p.metrics.NoClaim++
			}
			p.mu.Unlock()
			if e != nil && ctx.Err() == nil {
				p.recordError("process", e)
			}
			// Wake only after a committed decision; failures are retried by bounded periodic poll.
			if terminal {
				p.Wake()
			}
		}
	}
}

// Run is single-use. Cancellation stops dispatch, closes the producer-owned jobs channel,
// cancels in-flight DB transactions and waits for workers. Unclaimed work remains durable.
func (p *Pool) Run(ctx context.Context) {
	p.mu.Lock()
	p.metrics.Running = true
	p.mu.Unlock()
	var wg sync.WaitGroup
	for i := 0; i < p.cfg.Workers; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); p.worker(ctx) }()
	}
	ticker := time.NewTicker(p.cfg.Poll)
	defer ticker.Stop()
	p.dispatch(ctx)
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case <-ticker.C:
			p.dispatch(ctx)
		case <-p.wake:
			p.dispatch(ctx)
		}
	}
	close(p.jobs)
	wg.Wait()
	for range p.jobs {
	}
	p.mu.Lock()
	clear(p.scheduled)
	p.metrics.Running = false
	p.mu.Unlock()
}
