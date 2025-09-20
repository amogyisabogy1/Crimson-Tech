package main

import (
	"context"
	"sync"
	"testing"

	counterv1 "grpc-svelte-counter/server/gen/counter/v1"
)

func TestIncrementConcurrent(t *testing.T) {
	globalCounter.Store(0)
	s := &counterServer{}
	const n = 1000
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_, err := s.Increment(context.Background(), &counterv1.IncrementRequest{})
			if err != nil {
				t.Errorf("Increment error: %v", err)
			}
		}()
	}
	wg.Wait()
	if got := globalCounter.Load(); got != n {
		t.Fatalf("want %d, got %d", n, got)
	}
}
