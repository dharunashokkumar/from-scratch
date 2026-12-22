package drill

import (
	"context"
	"sync"
)

// RunPool runs fn on every job with at most workers calls at once.
func RunPool(ctx context.Context, workers int, jobs []int, fn func(ctx context.Context, job int) (int, error)) ([]int, error) {
	if workers < 1 {
		workers = 1
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	results := make([]int, len(jobs))
	idx := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range idx {
				r, err := fn(ctx, jobs[i])
				if err != nil {
					cancel(err) // first cause wins
					continue    // keep draining idx so the feeder never blocks
				}
				results[i] = r
			}
		})
	}
feed:
	for i := range jobs {
		select {
		case idx <- i:
		case <-ctx.Done():
			break feed
		}
	}
	close(idx)
	wg.Wait()
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	return results, nil
}
