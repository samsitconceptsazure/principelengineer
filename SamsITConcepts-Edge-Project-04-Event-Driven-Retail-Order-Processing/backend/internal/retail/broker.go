package retail

import (
	"context"
	"errors"
	"fmt"
	"github.com/nats-io/nats.go"
	"log/slog"
	"time"
)

type Broker struct {
	Conn *nats.Conn
	JS   nats.JetStreamContext
}

func Connect(ctx context.Context, url string) (Broker, error) {
	for {
		nc, e := nats.Connect(url, nats.Name("samsit-edge-p04"), nats.Timeout(2*time.Second), nats.MaxReconnects(-1), nats.ReconnectWait(time.Second), nats.DisconnectErrHandler(func(_ *nats.Conn, _ error) { slog.Warn("broker_disconnected") }), nats.ReconnectHandler(func(_ *nats.Conn) { slog.Info("broker_reconnected") }))
		if e == nil {
			js, e := nc.JetStream(nats.MaxWait(2 * time.Second))
			if e == nil {
				b := Broker{nc, js}
				if e = b.Ensure(); e == nil {
					return b, nil
				}
			}
			nc.Close()
		}
		slog.Warn("broker_not_ready")
		select {
		case <-ctx.Done():
			return Broker{}, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
func (b Broker) Ensure() error {
	cfg := &nats.StreamConfig{Name: Stream, Subjects: []string{"retail.order.*"}, Storage: nats.FileStorage, Retention: nats.LimitsPolicy, Discard: nats.DiscardNew, MaxAge: 7 * 24 * time.Hour, MaxBytes: 256 * 1024 * 1024, MaxMsgSize: 16384, Duplicates: 2 * time.Minute, Replicas: 1}
	if _, e := b.JS.StreamInfo(Stream); e != nil {
		if !errors.Is(e, nats.ErrStreamNotFound) {
			return e
		}
		if _, e = b.JS.AddStream(cfg); e != nil {
			if _, x := b.JS.StreamInfo(Stream); x != nil {
				return e
			}
		}
	}
	// Durable explicit-ack pull consumer; broker retries are intentionally unbounded.
	// Application handles configured business retry budget with durable DLQ; infrastructure errors keep retrying.
	if _, e := b.JS.ConsumerInfo(Stream, Durable); e != nil {
		if !errors.Is(e, nats.ErrConsumerNotFound) {
			return e
		}
		_, e = b.JS.AddConsumer(Stream, &nats.ConsumerConfig{Durable: Durable, FilterSubject: Created, AckPolicy: nats.AckExplicitPolicy, DeliverPolicy: nats.DeliverAllPolicy, AckWait: 15 * time.Second, MaxDeliver: -1, MaxAckPending: 64})
		if e != nil {
			if _, x := b.JS.ConsumerInfo(Stream, Durable); x != nil {
				return e
			}
		}
	}
	return nil
}
func (b Broker) Publish(ctx context.Context, o Outbox) error {
	m := nats.NewMsg(o.EventType)
	m.Data = o.Payload
	m.Header.Set(nats.MsgIdHdr, o.EventID)
	ack, e := b.JS.PublishMsg(m, nats.Context(ctx))
	if e != nil {
		return e
	}
	if ack.Stream != Stream {
		return fmt.Errorf("unexpected stream %s", ack.Stream)
	}
	slog.Info("event_published", "event_id", o.EventID, "subject", o.EventType, "broker_duplicate", ack.Duplicate)
	return nil
}
func RunPublisher(ctx context.Context, s Store, b Broker) error {
	for ctx.Err() == nil {
		call, cancel := context.WithTimeout(ctx, 5*time.Second)
		ok, e := s.PublishOne(call, b.Publish)
		cancel()
		delay := 150 * time.Millisecond
		if e != nil {
			if ctx.Err() != nil {
				break
			}
			slog.Warn("outbox_publish_retry", "error_type", fmt.Sprintf("%T", e))
			delay = time.Second
		} else if ok {
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(delay):
		}
	}
	return nil
}
func RunWorker(ctx context.Context, s Store, b Broker, f Faults) error {
	// Bind existing durable consumer; no queue deletion on shutdown.
	sub, e := b.JS.PullSubscribe(Created, Durable, nats.Bind(Stream, Durable))
	if e != nil {
		return e
	}
	defer sub.Unsubscribe()
	for ctx.Err() == nil {
		msgs, e := sub.Fetch(1, nats.MaxWait(time.Second))
		if e != nil {
			if ctx.Err() != nil {
				break
			}
			if !errors.Is(e, nats.ErrTimeout) {
				slog.Warn("fetch_retry", "error_type", fmt.Sprintf("%T", e))
				select {
				case <-ctx.Done():
				case <-time.After(time.Second):
				}
			}
			continue
		}
		for _, m := range msgs {
			md, e := m.Metadata()
			if e != nil {
				_ = m.NakWithDelay(time.Second)
				continue
			}
			call, cancel := context.WithTimeout(ctx, 8*time.Second)
			result, e := s.Process(call, m.Data, md.NumDelivered, f)
			cancel()
			ev, _ := ParseCreated(m.Data)
			if e != nil {
				delay := time.Second
				if md.NumDelivered > 1 {
					delay = 2 * time.Second
				}
				if !errors.Is(e, ErrRetry) {
					delay = 3 * time.Second
				}
				slog.Warn("event_retry", "event_id", ev.EventID, "request_id", ev.RequestID, "delivery", md.NumDelivered, "injected", errors.Is(e, ErrRetry))
				if x := m.NakWithDelay(delay); x != nil {
					slog.Warn("nak_failed")
				}
				continue
			}
			ackctx, acancel := context.WithTimeout(ctx, 2*time.Second)
			e = m.AckSync(nats.Context(ackctx))
			acancel()
			slog.Info("event_consumed", "event_id", ev.EventID, "request_id", ev.RequestID, "delivery", md.NumDelivered, "outcome", result, "acknowledged", e == nil)
		}
	}
	return nil
}
