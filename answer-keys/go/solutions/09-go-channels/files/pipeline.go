// Package pipeline builds channel pipelines, a worker pool and a fan-in.
package pipeline

import "sync"

// Gen sends every number on the returned channel, then closes it.
func Gen(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

// Square sends n*n for every n from in, then closes its output.
func Square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

// Sum adds every number from in until in is closed.
func Sum(in <-chan int) int {
	total := 0
	for n := range in {
		total += n
	}
	return total
}

// Pool runs f on every job with `workers` goroutines.
func Pool(jobs []int, workers int, f func(int) int) []int {
	if workers < 1 {
		workers = 1
	}
	out := make([]int, len(jobs))
	idx := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range idx {
				out[i] = f(jobs[i])
			}
		})
	}
	for i := range jobs {
		idx <- i
	}
	close(idx)
	wg.Wait()
	return out
}

// Merge copies every value from all inputs onto one output channel.
func Merge(ins ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, in := range ins {
		wg.Go(func() {
			for v := range in {
				out <- v
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// CollectEvens returns the even numbers of nums, in order.
func CollectEvens(nums []int) []int {
	ch := make(chan int)
	go func() {
		defer close(ch) // the fix: the sender closes, so the range below ends
		for _, n := range nums {
			if n%2 == 0 {
				ch <- n
			}
		}
	}()
	var out []int
	for v := range ch {
		out = append(out, v)
	}
	return out
}
