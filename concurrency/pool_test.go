package concurrency_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/derekpedersen/go-utils/concurrency"
)

func TestRunProcessesAllTasks(t *testing.T) {
	var count int32
	tasks := []concurrency.Task{
		func(context.Context) error { atomic.AddInt32(&count, 1); return nil },
		func(context.Context) error { atomic.AddInt32(&count, 1); return nil },
		func(context.Context) error { atomic.AddInt32(&count, 1); return nil },
	}

	err := concurrency.Run(context.Background(), tasks, concurrency.RunConfig{Workers: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 3 {
		t.Fatalf("got %d completed tasks", count)
	}
}

func TestRunCollectsErrors(t *testing.T) {
	tasks := []concurrency.Task{
		func(context.Context) error { return errors.New("one") },
		func(context.Context) error { return nil },
		func(context.Context) error { return errors.New("two") },
	}

	err := concurrency.Run(context.Background(), tasks, concurrency.RunConfig{Workers: 3})
	if err == nil {
		t.Fatal("expected error")
	}
	multi, ok := err.(*concurrency.MultiError)
	if !ok {
		t.Fatalf("expected MultiError, got %T", err)
	}
	if len(multi.Errors) != 2 {
		t.Fatalf("got %d errors", len(multi.Errors))
	}
}

func TestRunFailFastStopsScheduling(t *testing.T) {
	startGate := make(chan struct{})
	releaseGate := make(chan struct{})
	var started int32
	tasks := []concurrency.Task{
		func(context.Context) error {
			atomic.AddInt32(&started, 1)
			close(startGate)
			return errors.New("boom")
		},
		func(context.Context) error {
			atomic.AddInt32(&started, 1)
			<-releaseGate
			return nil
		},
		func(context.Context) error {
			atomic.AddInt32(&started, 1)
			<-releaseGate
			return nil
		},
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- concurrency.Run(context.Background(), tasks, concurrency.RunConfig{Workers: 1, FailFast: true})
	}()

	select {
	case <-startGate:
	case <-time.After(2 * time.Second):
		t.Fatal("first task did not start")
	}
	close(releaseGate)

	err := <-errCh
	if err == nil {
		t.Fatal("expected error")
	}
	if started != 1 {
		t.Fatalf("expected only first task to start, got %d", started)
	}
}

func TestRunRespectsParentContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := concurrency.Run(ctx, []concurrency.Task{
		func(context.Context) error { return nil },
	}, concurrency.RunConfig{Workers: 1})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
