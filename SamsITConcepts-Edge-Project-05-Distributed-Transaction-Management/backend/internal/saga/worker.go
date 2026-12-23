package saga

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	InventoryURL string
	PaymentURL   string
	Token        string
	HTTP         *http.Client
}
type RemoteError struct{ Code int }

func (e RemoteError) Error() string { return fmt.Sprintf("dependency HTTP %d", e.Code) }
func (c Client) call(ctx context.Context, base, path, rid string, body any, out any) error {
	call, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	method := "GET"
	var reader io.Reader
	if body != nil {
		b, e := json.Marshal(body)
		if e != nil {
			return e
		}
		reader = bytes.NewReader(b)
		method = "POST"
	}
	r, e := http.NewRequestWithContext(call, method, strings.TrimRight(base, "/")+path, reader)
	if e != nil {
		return errors.New("dependency request invalid")
	}
	r.Header.Set("Authorization", "Bearer "+c.Token)
	r.Header.Set("X-Request-ID", rid)
	r.Header.Set("Content-Type", "application/json")
	h := c.HTTP
	if h == nil {
		h = &http.Client{Timeout: 3500 * time.Millisecond}
	}
	resp, e := h.Do(r)
	if e != nil {
		return errors.New("dependency timeout or transport unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return RemoteError{resp.StatusCode}
	}
	d := json.NewDecoder(io.LimitReader(resp.Body, 1<<20))
	if e = d.Decode(out); e != nil {
		return errors.New("invalid dependency response")
	}
	return nil
}
func (c Client) Products(ctx context.Context, rid string) ([]Product, error) {
	var v []Product
	e := c.call(ctx, c.InventoryURL, "/internal/products", rid, nil, &v)
	return v, e
}
func (c Client) Reservation(ctx context.Context, k, rid string) (Reservation, error) {
	var v Reservation
	e := c.call(ctx, c.InventoryURL, "/internal/reservations/"+k, rid, nil, &v)
	return v, e
}
func (c Client) Payment(ctx context.Context, k, rid string) (Payment, error) {
	var v Payment
	e := c.call(ctx, c.PaymentURL, "/internal/payments/"+k, rid, nil, &v)
	return v, e
}

type Decision struct {
	Next, Reason, Action string
	Price                int64
}

func (c Client) Step(ctx context.Context, o Saga) (Decision, error) {
	d := Decision{Price: o.Price, Reason: o.Reason}
	fail := errors.New("unexpected dependency state; operator investigation required")
	switch o.State {
	case "reserve_pending":
		var v Reservation
		e := c.call(ctx, c.InventoryURL, "/internal/reservations", o.RequestID, Intent{o.OrderKey, o.SKU, o.Quantity, "normal"}, &v)
		if e != nil {
			return d, e
		}
		if v.OrderKey != o.OrderKey || v.SKU != o.SKU || v.Quantity != o.Quantity {
			return d, fail
		}
		if v.Status == "rejected" {
			d.Next = "rejected"
			d.Reason = v.Reason
			d.Action = "inventory_rejected"
			return d, nil
		}
		if v.Status != "reserved" || v.Price < 1 || v.Price > 100000000 {
			return d, fail
		}
		d.Next = "charge_pending"
		d.Price = v.Price
		d.Action = "inventory_reserved"
	case "charge_pending":
		var v Payment
		e := c.call(ctx, c.PaymentURL, "/internal/payments", o.RequestID, ChargeRequest{o.OrderKey, o.Amount, o.Scenario == "payment_decline"}, &v)
		if e != nil {
			return d, e
		}
		if v.OrderKey != o.OrderKey || v.Amount != o.Amount || v.Decline != (o.Scenario == "payment_decline") {
			return d, fail
		}
		if v.Status == "declined" {
			d.Next = "release_pending"
			d.Reason = "payment_declined"
			d.Action = "payment_declined"
			return d, nil
		}
		if v.Status != "charged" {
			return d, fail
		}
		if o.Scenario == "fulfillment_failure" {
			d.Next = "refund_pending"
			d.Reason = "fulfillment_failed"
			d.Action = "charge_committed_fulfillment_fault"
		} else {
			d.Next = "confirm_pending"
			d.Action = "payment_charged"
		}
	case "confirm_pending":
		var v Reservation
		e := c.call(ctx, c.InventoryURL, "/internal/reservations/"+o.OrderKey+"/confirm", o.RequestID, struct{}{}, &v)
		if e != nil {
			return d, e
		}
		if v.OrderKey != o.OrderKey || v.SKU != o.SKU || v.Quantity != o.Quantity || v.Price != o.Price || v.Status != "confirmed" {
			return d, fail
		}
		d.Next = "completed"
		d.Action = "inventory_confirmed"
	case "refund_pending":
		var v Payment
		e := c.call(ctx, c.PaymentURL, "/internal/payments/"+o.OrderKey+"/refund", o.RequestID, struct{}{}, &v)
		if e != nil {
			return d, e
		}
		if v.OrderKey != o.OrderKey || v.Amount != o.Amount || v.Status != "refunded" {
			return d, fail
		}
		d.Next = "release_pending"
		d.Action = "payment_refunded"
	case "release_pending":
		var v Reservation
		e := c.call(ctx, c.InventoryURL, "/internal/reservations/"+o.OrderKey+"/release", o.RequestID, struct{}{}, &v)
		if e != nil {
			return d, e
		}
		if v.OrderKey != o.OrderKey || v.SKU != o.SKU || v.Quantity != o.Quantity || v.Price != o.Price || v.Status != "released" {
			return d, fail
		}
		d.Next = "compensated"
		d.Action = "inventory_released"
	default:
		return d, ErrInvalid
	}
	return d, nil
}

type Worker struct {
	Store            Store
	Client           Client
	PauseAfterCharge bool
}

func (w Worker) Run(ctx context.Context) error {
	for ctx.Err() == nil {
		q, cancel := context.WithTimeout(ctx, 3*time.Second)
		v, e := w.Store.Claim(q, 8*time.Second)
		cancel()
		if e != nil {
			if !errors.Is(e, ErrNotFound) {
				slog.Warn("claim_error", "type", fmt.Sprintf("%T", e))
			}
			select {
			case <-ctx.Done():
			case <-time.After(180 * time.Millisecond):
			}
			continue
		}
		slog.Info("step_claimed", "order_key", v.OrderKey, "request_id", v.RequestID, "state", v.State, "attempt", v.StepAttempts)
		d, e := w.Client.Step(ctx, v)
		// For crash lab only: pause after a real charge committed, before recording next saga state.
		if e == nil && w.PauseAfterCharge && strings.HasPrefix(v.OrderKey, "crash-") && v.State == "charge_pending" && (d.Next == "confirm_pending" || d.Next == "refund_pending") {
			slog.Warn("lab_pause_after_charge", "order_key", v.OrderKey, "request_id", v.RequestID)
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(30 * time.Second):
			}
		}
		if ctx.Err() != nil {
			return nil
		}
		q, cancel = context.WithTimeout(ctx, 2*time.Second)
		if e != nil {
			delay := time.Duration(v.StepAttempts) * time.Second
			if delay > 5*time.Second {
				delay = 5 * time.Second
			}
			err := w.Store.Retry(q, v, e.Error(), delay)
			slog.Warn("step_retry", "order_key", v.OrderKey, "state", v.State, "reason", e.Error(), "scheduled", err == nil)
		} else {
			err := w.Store.Advance(q, v, d.Next, d.Reason, d.Action, d.Price)
			slog.Info("step_result", "order_key", v.OrderKey, "request_id", v.RequestID, "from", v.State, "to", d.Next, "action", d.Action, "persisted", err == nil)
		}
		cancel()
	}
	return nil
}
