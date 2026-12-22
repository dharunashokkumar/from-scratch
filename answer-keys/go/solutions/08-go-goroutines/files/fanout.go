// Package fanout runs slow jobs (pretend HTTP fetches) at the same time.
package fanout

import "sync"

// Fetcher is a slow call, like an HTTP GET.
type Fetcher func(url string) (string, error)

// Result is what one fetch produced. Results[i] always belongs to urls[i].
type Result struct {
	URL  string
	Body string
	Err  error
}

// FetchSerial calls fetch for every URL, one after another.
func FetchSerial(urls []string, fetch Fetcher) []Result {
	results := make([]Result, len(urls))
	for i, u := range urls {
		body, err := fetch(u)
		results[i] = Result{URL: u, Body: body, Err: err}
	}
	return results
}

// FetchAll calls fetch for every URL at the same time and waits for all.
func FetchAll(urls []string, fetch Fetcher) []Result {
	results := make([]Result, len(urls))
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body, err := fetch(u)
			results[i] = Result{URL: u, Body: body, Err: err} // only slot i: no race
		}()
	}
	wg.Wait()
	return results
}

// FetchLimited is FetchAll with at most limit fetches at the same time.
func FetchLimited(urls []string, fetch Fetcher, limit int) []Result {
	if limit < 1 {
		limit = 1
	}
	results := make([]Result, len(urls))
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Go(func() {
			sem <- struct{}{}        // take a slot; blocks while limit are busy
			defer func() { <-sem }() // give it back
			body, err := fetch(u)
			results[i] = Result{URL: u, Body: body, Err: err}
		})
	}
	wg.Wait()
	return results
}

// Start begins FetchAll in the background and returns at once.
func Start(urls []string, fetch Fetcher) (wait func() []Result) {
	done := make(chan struct{})
	var results []Result
	go func() {
		defer close(done)
		results = FetchAll(urls, fetch)
	}()
	return func() []Result {
		<-done // close(done) happens after results is written
		return results
	}
}
