// Package concurrency provides context-aware task execution helpers.
package concurrency

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type Task func(context.Context) error

type RunConfig struct {
	Workers  int
	FailFast bool
}

type MultiError struct {
	Errors []error
}

func (e *MultiError) Error() string {
	if e == nil || len(e.Errors) == 0 {
		return ""
	}
	return fmt.Sprintf("concurrency: %d task(s) failed", len(e.Errors))
}

func (e *MultiError) Unwrap() error {
	if e == nil || len(e.Errors) == 0 {
		return nil
	}
	return e.Errors[0]
}

func Run(ctx context.Context, tasks []Task, config RunConfig) error {
	if len(tasks) == 0 {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if config.Workers <= 0 {
		config.Workers = 1
	}

	parentCtx := ctx
	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	taskChannel := make(chan Task)
	errorChannel := make(chan error, len(tasks))

	var workers sync.WaitGroup
	for worker := 0; worker < config.Workers; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for {
				select {
				case <-workerCtx.Done():
					return
				case task, ok := <-taskChannel:
					if !ok {
						return
					}
					if task == nil {
						continue
					}
					if err := task(workerCtx); err != nil {
						errorChannel <- err
						if config.FailFast {
							cancel()
						}
					}
				}
			}
		}()
	}

producer:
	for _, task := range tasks {
		if config.FailFast && workerCtx.Err() != nil {
			break
		}
		select {
		case <-workerCtx.Done():
			if config.FailFast {
				break producer
			}
		case taskChannel <- task:
		}
	}
	close(taskChannel)
	workers.Wait()
	close(errorChannel)

	collected := make([]error, 0)
	for err := range errorChannel {
		if err != nil {
			collected = append(collected, err)
		}
	}
	if len(collected) > 0 {
		return &MultiError{Errors: collected}
	}
	if parentCtx.Err() != nil {
		return parentCtx.Err()
	}
	if config.FailFast && workerCtx.Err() != nil {
		if errors.Is(workerCtx.Err(), context.Canceled) {
			return context.Canceled
		}
		return workerCtx.Err()
	}
	return nil
}
