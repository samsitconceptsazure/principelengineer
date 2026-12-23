package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/nats-io/nats.go"
	r "github.com/samsitconcepts/edge-events/internal/retail"
	"os"
	"time"
)

func run() error {
	url := flag.String("url", "nats://127.0.0.1:4222", "local NATS URL")
	mode := flag.String("mode", "info", "info|duplicate|poison")
	file := flag.String("file", "", "created event JSON file for duplicate")
	flag.Parse()
	nc, e := nats.Connect(*url, nats.Timeout(2*time.Second))
	if e != nil {
		return e
	}
	defer nc.Close()
	js, e := nc.JetStream(nats.MaxWait(3 * time.Second))
	if e != nil {
		return e
	}
	switch *mode {
	case "info":
		stream, e := js.StreamInfo(r.Stream)
		if e != nil {
			return e
		}
		consumer, e := js.ConsumerInfo(r.Stream, r.Durable)
		if e != nil {
			return e
		}
		v := map[string]any{"stream_messages": stream.State.Msgs, "consumer_pending": consumer.NumPending, "ack_pending": consumer.NumAckPending, "redelivered": consumer.NumRedelivered, "delivered": consumer.Delivered}
		return json.NewEncoder(os.Stdout).Encode(v)
	case "duplicate", "poison":
		raw := []byte(`{"event_type":"retail.order.created","version":999,"invalid":true}`)
		if *mode == "duplicate" {
			if *file == "" {
				return fmt.Errorf("-file required")
			}
			raw, e = os.ReadFile(*file)
			if e != nil {
				return e
			}
			if _, e = r.ParseCreated(raw); e != nil {
				return fmt.Errorf("not a valid created event: %w", e)
			}
		}
		// Deliberately different transport ID bypasses broker deduplication, while payload event_id remains identical.
		m := nats.NewMsg(r.Created)
		m.Data = raw
		m.Header.Set(nats.MsgIdHdr, "lab-"+r.ID())
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		ack, e := js.PublishMsg(m, nats.Context(ctx))
		if e != nil {
			return e
		}
		return json.NewEncoder(os.Stdout).Encode(ack)
	default:
		return fmt.Errorf("unknown mode")
	}
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
