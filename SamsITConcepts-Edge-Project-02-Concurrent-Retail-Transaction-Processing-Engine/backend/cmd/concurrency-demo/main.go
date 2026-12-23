// A Go-only teaching exercise; the actual engine uses real PostgreSQL.
package main

import (
	"context"
	"flag"
	"fmt"
	"sync"
	"time"
)

func main() {
	jobs := flag.Int("jobs", 12, "number of synthetic jobs")
	workers := flag.Int("workers", 3, "number of goroutines")
	buffer := flag.Int("buffer", 2, "channel capacity; 0 is unbuffered")
	cancelAfter := flag.Duration("cancel-after", 0, "optional cancellation deadline")
	flag.Parse()
	if *jobs < 1 || *jobs > 1000 || *workers < 1 || *workers > 32 || *buffer < 0 || *buffer > 256 {
		panic("invalid demo limits")
	}
	ctx, cancel := context.WithCancel(context.Background())
	if *cancelAfter > 0 {
		cancel()
		ctx, cancel = context.WithTimeout(context.Background(), *cancelAfter)
	}
	defer cancel()
	input := make(chan int, *buffer)
	results := make(chan int)
	var wg sync.WaitGroup
	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case id, ok := <-input:
					if !ok {
						return
					}
					select {
					case <-ctx.Done():
						return
					case <-time.After(20 * time.Millisecond):
					}
					select {
					case <-ctx.Done():
						return
					case results <- id:
					}
				}
			}
		}()
	}
	go func() {
		defer close(input)
		for i := 1; i <= *jobs; i++ {
			select {
			case <-ctx.Done():
				return
			case input <- i:
			}
		}
	}()
	go func() { wg.Wait(); close(results) }()
	seen := 0
	for id := range results {
		fmt.Printf("completed job %d\n", id)
		seen++
	}
	fmt.Printf("completed %d/%d jobs; canceled=%v\n", seen, *jobs, ctx.Err() != nil)
}
