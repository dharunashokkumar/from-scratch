package auth

import (
	"sync"
	"time"
)

// limiter counts failures per key in a fixed window (in memory, per process).
type limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	now    func() time.Time
	m      map[string]*bucket
	sweep  time.Time
}

type bucket struct {
	n     int
	start time.Time
}

func newLimiter(max int, window time.Duration, now func() time.Time) *limiter {
	return &limiter{max: max, window: window, now: now, m: map[string]*bucket{}}
}

func (l *limiter) get(key string, now time.Time) *bucket {
	if now.Sub(l.sweep) > l.window {
		for k, b := range l.m {
			if now.Sub(b.start) > l.window {
				delete(l.m, k)
			}
		}
		l.sweep = now
	}
	b := l.m[key]
	if b == nil || now.Sub(b.start) > l.window {
		b = &bucket{start: now}
		l.m[key] = b
	}
	return b
}

// allow reports whether another attempt is permitted.
func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.get(key, l.now()).n < l.max
}

func (l *limiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.get(key, l.now()).n++
}

func (l *limiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.m, key)
}
