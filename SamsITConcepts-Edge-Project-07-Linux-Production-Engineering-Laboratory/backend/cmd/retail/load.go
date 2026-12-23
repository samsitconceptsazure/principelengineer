package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"time"
)

func load(parent context.Context, kind string, seconds int) error {
	if seconds < 1 || seconds > 30 {
		return fmt.Errorf("duration must be 1–30 seconds")
	}
	if kind != "cpu" && kind != "memory" && kind != "disk" {
		return fmt.Errorf("unsupported load kind")
	}
	ctx, cancel := context.WithTimeout(parent, time.Duration(seconds)*time.Second)
	defer cancel()
	slog.Info("bounded_load_started", "kind", kind, "seconds", seconds, "pid", os.Getpid())
	switch kind {
	case "cpu":
		// One CPU-bound goroutine, not one per logical core.
		var b [32]byte
		for ctx.Err() == nil {
			b = sha256.Sum256(b[:])
		}
		runtime.KeepAlive(b)
	case "memory":
		b := make([]byte, 64<<20)
		for i := 0; i < len(b); i += 4096 {
			b[i] = byte(i / 4096)
		}
		<-ctx.Done()
		runtime.KeepAlive(b)
	case "disk":
		dir, e := os.MkdirTemp("", "samsit-p07-load-")
		if e != nil {
			return e
		}
		defer os.RemoveAll(dir)
		f, e := os.Create(dir + "/bounded.bin")
		if e != nil {
			return e
		}
		defer f.Close()
		buf := make([]byte, 1<<20)
		for i := 0; i < 16; i++ {
			if ctx.Err() != nil {
				break
			}
			if _, e = f.Write(buf); e != nil {
				return e
			}
		}
		if e = f.Sync(); e != nil {
			return e
		}
		<-ctx.Done()
	}
	slog.Info("bounded_load_finished", "kind", kind)
	return nil
}
