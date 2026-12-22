// Package fetchctx makes slow calls that respect deadlines and cancellation.
package fetchctx

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Fetch pretends to call a slow dependency that answers after d.
func Fetch(ctx context.Context, d time.Duration, body string) (string, error) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return body, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Backend is one replica of a service we can ask.
type Backend func(ctx context.Context) (string, error)

// FirstResponse returns the first successful answer and cancels the rest.
func FirstResponse(ctx context.Context, backends []Backend) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // the losers see ctx.Done() as soon as we return

	type answer struct {
		body string
		err  error
	}
	answers := make(chan answer, len(backends)) // room for all: nobody blocks on send
	for _, b := range backends {
		go func() {
			body, err := b(ctx)
			answers <- answer{body, err}
		}()
	}
	var errs []error
	for range backends {
		select {
		case a := <-answers:
			if a.err == nil {
				return a.body, nil
			}
			errs = append(errs, a.err)
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return "", errors.Join(errs...)
}

// WithTimeout runs f with a deadline d and gives up at the deadline.
func WithTimeout(ctx context.Context, d time.Duration, f func(ctx context.Context) (string, error)) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, d)
	defer cancel()
	type answer struct {
		body string
		err  error
	}
	ch := make(chan answer, 1) // buffer 1: a late f can still send and exit
	go func() {
		body, err := f(ctx)
		ch <- answer{body, err}
	}()
	select {
	case a := <-ch:
		return a.body, a.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Counter sends 1, 2, 3, ... every `every` until ctx is done.
func Counter(ctx context.Context, every time.Duration) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		tick := time.NewTicker(every)
		defer tick.Stop()
		for n := 1; ; n++ {
			select {
			case <-tick.C:
			case <-ctx.Done():
				return
			}
			select {
			case out <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Retry calls op up to attempts times with exponential backoff.
func Retry(ctx context.Context, attempts int, base time.Duration, op func(ctx context.Context) error) error {
	var last error
	wait := base
	for i := 0; i < attempts; i++ {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("retry stopped after %d tries: %w", i, err)
		}
		if last = op(ctx); last == nil {
			return nil
		}
		if i == attempts-1 {
			break
		}
		t := time.NewTimer(wait)
		select {
		case <-t.C:
		case <-ctx.Done():
			t.Stop()
			return fmt.Errorf("retry stopped after %d tries (last error: %v): %w", i+1, last, ctx.Err())
		}
		wait *= 2
	}
	return last
}
