package auth

import (
	"net/netip"
	"sync"
	"time"
)

// Limiter counts attempts per key in a fixed window (in memory, per process).
//
// Take reserves an attempt before the work starts, so a burst of parallel
// requests cannot all slip in under the limit. Give it back with Release when
// the attempt should not count (a correct password, an internal error).
type Limiter struct {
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

// NewLimiter allows max attempts per key in each window.
func NewLimiter(max int, window time.Duration, now func() time.Time) *Limiter {
	if now == nil {
		now = time.Now
	}
	return &Limiter{max: max, window: window, now: now, m: map[string]*bucket{}}
}

// Take counts one attempt and reports whether it is allowed.
func (l *Limiter) Take(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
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
	if b.n >= l.max {
		return false
	}
	b.n++
	return true
}

// Release gives back one attempt taken with Take.
func (l *Limiter) Release(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if b := l.m[key]; b != nil && b.n > 0 {
		b.n--
	}
}

// Reset forgets every attempt of key.
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.m, key)
}

// IPKey turns a client IP into a rate-limit key. An IPv6 customer owns a whole
// /64, so single addresses in it must not each get their own allowance.
func IPKey(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	a = a.Unmap().WithZone("")
	if a.Is4() {
		return a.String()
	}
	p, err := a.Prefix(64)
	if err != nil {
		return a.String()
	}
	return p.String()
}
