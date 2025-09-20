package main

import (
	"context"
	"sync/atomic"

	counterv1 "grpc-svelte-counter/server/gen/counter/v1"
)

var globalCounter atomic.Uint64

type counterServer struct {
	counterv1.UnimplementedCounterServer
}

func (s *counterServer) Increment(ctx context.Context, _ *counterv1.IncrementRequest) (*counterv1.IncrementResponse, error) {
	newVal := globalCounter.Add(1)
	return &counterv1.IncrementResponse{NewValue: int64(newVal)}, nil
}
