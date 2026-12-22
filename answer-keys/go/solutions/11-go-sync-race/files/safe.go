// Package safe holds small types that many goroutines use at the same time.
package safe

import (
	"sync"
	"sync/atomic"
)

// SafeCounter counts events from many goroutines.
type SafeCounter struct {
	mu sync.Mutex
	n  int
}

// Inc adds one.
func (c *SafeCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

// Value returns the current count.
func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// Cache is an in-memory key/value store used by many goroutines.
type Cache struct {
	mu sync.RWMutex
	m  map[string]string
}

// NewCache returns an empty, ready-to-use cache.
func NewCache() *Cache {
	return &Cache{m: make(map[string]string)}
}

// Get returns the value for key and whether it was there.
func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.m[key]
	return v, ok
}

// Set stores value under key.
func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[key] = value
}

// Len returns how many keys are stored.
func (c *Cache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.m)
}

// Config is the app's settings.
type Config struct {
	DSN  string
	Port int
}

// LazyConfig loads the config exactly once, on first use.
type LazyConfig struct {
	Load func() *Config
	once sync.Once
	cfg  *Config
}

// Get returns the config, loading it on first use.
func (l *LazyConfig) Get() *Config {
	l.once.Do(func() { l.cfg = l.Load() })
	return l.cfg
}

// HitCounter counts page hits with sync/atomic.
type HitCounter struct {
	hits atomic.Int64
}

// Hit records one hit.
func (h *HitCounter) Hit() { h.hits.Add(1) }

// Hits returns the number of hits so far.
func (h *HitCounter) Hits() int64 { return h.hits.Load() }

// Reset sets the count to zero and returns the old count, in one atomic step.
func (h *HitCounter) Reset() int64 { return h.hits.Swap(0) }

// Account is a bank account with its own lock.
type Account struct {
	ID      int
	mu      sync.Mutex
	balance int
}

// NewAccount opens an account with a starting balance.
func NewAccount(id, balance int) *Account { return &Account{ID: id, balance: balance} }

// Balance returns the current balance.
func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

// Transfer moves amount between accounts, always locking the lower ID first.
func Transfer(from, to *Account, amount int) {
	first, second := from, to
	if second.ID < first.ID {
		first, second = second, first
	}
	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()
	from.balance -= amount
	to.balance += amount
}
