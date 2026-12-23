package resilience

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Config struct {
	AttemptTimeout time.Duration
	Budget         time.Duration
	Attempts       int
	Backoff        time.Duration
	Jitter         time.Duration
	Threshold      int
	OpenFor        time.Duration
	Bulkhead       int
}

func DefaultConfig() Config {
	return Config{400 * time.Millisecond, 1600 * time.Millisecond, 3, 70 * time.Millisecond, 30 * time.Millisecond, 3, 5 * time.Second, 4}
}

type Stats struct {
	State               string `json:"state"`
	OpenRemainingMS     int64  `json:"open_remaining_ms"`
	ConsecutiveFailures int    `json:"consecutive_failures"`
	Calls               uint64 `json:"calls"`
	Attempts            uint64 `json:"attempts"`
	Retries             uint64 `json:"retries"`
	Successes           uint64 `json:"successes"`
	Failures            uint64 `json:"failures"`
	Timeouts            uint64 `json:"timeouts"`
	NonRetryable        uint64 `json:"non_retryable"`
	Cancelled           uint64 `json:"cancelled"`
	OpenRejected        uint64 `json:"open_rejected"`
	BulkheadRejected    uint64 `json:"bulkhead_rejected"`
	OpenTransitions     uint64 `json:"open_transitions"`
	HalfOpenTransitions uint64 `json:"half_open_transitions"`
	CloseTransitions    uint64 `json:"close_transitions"`
	CacheHits           uint64 `json:"cache_hits"`
	InFlight            int    `json:"in_flight"`
	PeakInFlight        int    `json:"peak_in_flight"`
	LastLatencyMS       int64  `json:"last_latency_ms"`
	LastError           string `json:"last_error"`
}
type Failure struct {
	Kind           string
	Retryable      bool
	BreakerFailure bool
}

func (e Failure) Error() string { return e.Kind }

type Client struct {
	name, base, token string
	cfg               Config
	http              *http.Client
	slots             chan struct{}
	mu                sync.Mutex
	stats             Stats
	openedUntil       time.Time
	generation        uint64
}

func NewClient(name, base, token string, cfg Config) *Client {
	return &Client{name: name, base: strings.TrimRight(base, "/"), token: token, cfg: cfg, http: &http.Client{Transport: &http.Transport{MaxIdleConns: 16, MaxIdleConnsPerHost: 8, IdleConnTimeout: 30 * time.Second}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, slots: make(chan struct{}, cfg.Bulkhead), stats: Stats{State: "closed"}}
}
func (c *Client) Snapshot() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.stats
	if s.State == "open" {
		v := time.Until(c.openedUntil).Milliseconds()
		if v > 0 {
			s.OpenRemainingMS = v
		}
	}
	return s
}
func (c *Client) CacheHit() { c.mu.Lock(); c.stats.CacheHits++; c.mu.Unlock() }
func (c *Client) admit() (uint64, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stats.Calls++
	if c.stats.State == "half_open" || (c.stats.State == "open" && time.Now().Before(c.openedUntil)) {
		c.stats.OpenRejected++
		c.stats.LastError = "circuit_open"
		return 0, false, Failure{"circuit_open", false, false}
	}
	select {
	case c.slots <- struct{}{}:
	default:
		c.stats.BulkheadRejected++
		c.stats.LastError = "bulkhead_full"
		return 0, false, Failure{"bulkhead_full", false, false}
	}
	c.stats.InFlight++
	if c.stats.InFlight > c.stats.PeakInFlight {
		c.stats.PeakInFlight = c.stats.InFlight
	}
	probe := false
	if c.stats.State == "open" {
		c.stats.State = "half_open"
		c.stats.HalfOpenTransitions++
		c.generation++
		probe = true
		slog.Info("circuit_half_open", "dependency", c.name)
	}
	return c.generation, probe, nil
}
func (c *Client) finish(gen uint64, probe bool, start time.Time, e error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	<-c.slots
	c.stats.InFlight--
	c.stats.LastLatencyMS = time.Since(start).Milliseconds()
	var f Failure
	isFailure := errors.As(e, &f)
	bad := isFailure && f.BreakerFailure
	if e == nil {
		c.stats.Successes++
		c.stats.LastError = ""
	} else {
		c.stats.Failures++
		c.stats.LastError = e.Error()
		if isFailure && f.Kind == "caller_cancelled" {
			c.stats.Cancelled++
		} else if isFailure && !f.Retryable && !f.BreakerFailure {
			c.stats.NonRetryable++
		}
	}
	// Calls admitted under an older circuit generation still count as traffic but cannot change breaker state.
	if gen != c.generation {
		return
	}
	if probe {
		if bad {
			c.openLocked()
		} else if isFailure && f.Kind == "caller_cancelled" {
			c.stats.State = "open"
			c.openedUntil = time.Now()
			c.generation++
		} else {
			c.stats.State = "closed"
			c.stats.ConsecutiveFailures = 0
			c.stats.CloseTransitions++
			c.generation++
			slog.Info("circuit_closed", "dependency", c.name)
		}
		return
	}
	if c.stats.State != "closed" {
		return
	}
	if bad {
		c.stats.ConsecutiveFailures++
		if c.stats.ConsecutiveFailures >= c.cfg.Threshold {
			c.openLocked()
		}
	} else if !(isFailure && f.Kind == "caller_cancelled") {
		c.stats.ConsecutiveFailures = 0
	}
}
func (c *Client) openLocked() {
	c.stats.State = "open"
	c.openedUntil = time.Now().Add(c.cfg.OpenFor)
	c.stats.OpenTransitions++
	c.generation++
	slog.Warn("circuit_opened", "dependency", c.name)
}
func (c *Client) countAttempt(retry bool) {
	c.mu.Lock()
	c.stats.Attempts++
	if retry {
		c.stats.Retries++
	}
	c.mu.Unlock()
}
func (c *Client) countTimeout() { c.mu.Lock(); c.stats.Timeouts++; c.mu.Unlock() }
func (c *Client) Get(ctx context.Context, rid string, decode func([]byte) error) (err error) {
	gen, probe, e := c.admit()
	if e != nil {
		return e
	}
	start := time.Now()
	defer func() {
		c.finish(gen, probe, start, err)
		code := "ok"
		if err != nil {
			code = err.Error()
		}
		slog.Info("dependency_call", "dependency", c.name, "request_id", rid, "outcome", code, "duration_ms", time.Since(start).Milliseconds())
	}()
	budget, cancel := context.WithTimeout(ctx, c.cfg.Budget)
	defer cancel()
	max := c.cfg.Attempts
	if probe {
		max = 1
	}
	for j := 0; j < max; j++ {
		if ctx.Err() != nil {
			return Failure{"caller_cancelled", false, false}
		}
		if budget.Err() != nil {
			if err != nil {
				return err
			}
			return Failure{"budget_exhausted", true, true}
		}
		if j > 0 {
			delay := c.cfg.Backoff * time.Duration(1<<(j-1))
			if c.cfg.Jitter > 0 {
				delay += time.Duration(rand.Int64N(int64(c.cfg.Jitter) + 1))
			}
			select {
			case <-ctx.Done():
				return Failure{"caller_cancelled", false, false}
			case <-budget.Done():
				return err
			case <-time.After(delay):
			}
		}
		c.countAttempt(j > 0)
		call, stop := context.WithTimeout(budget, c.cfg.AttemptTimeout)
		req, e := http.NewRequestWithContext(call, http.MethodGet, c.base+"/internal/data", nil)
		if e != nil {
			stop()
			return Failure{"invalid_dependency_url", false, true}
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("X-Request-ID", rid)
		res, e := c.http.Do(req)
		if e == nil {
			if res.StatusCode == 200 {
				b, readErr := io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
				res.Body.Close()
				if readErr != nil {
					e = readErr
				} else if len(b) > 1<<20 || decode(b) != nil {
					err = Failure{"invalid_dependency_response", false, true}
				} else {
					stop()
					return nil
				}
			} else {
				res.Body.Close()
				switch res.StatusCode {
				case 502, 503, 504:
					err = Failure{fmt.Sprintf("http_%d", res.StatusCode), true, true}
				default:
					err = Failure{fmt.Sprintf("http_%d", res.StatusCode), false, res.StatusCode >= 500}
				}
			}
		}
		if e != nil {
			if ctx.Err() != nil {
				stop()
				return Failure{"caller_cancelled", false, false}
			}
			if errors.Is(call.Err(), context.DeadlineExceeded) {
				c.countTimeout()
				err = Failure{"attempt_timeout", true, true}
			} else {
				err = Failure{"transport_unavailable", true, true}
			}
		}
		stop()
		var f Failure
		if !errors.As(err, &f) || !f.Retryable {
			return err
		}
	}
	return err
}
