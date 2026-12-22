// Package orders is Ravi's small order service (fixed).
package orders

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// Order is one customer order.
type Order struct {
	ID   string `json:"id"`
	Item string `json:"item"`
	Qty  int    `json:"qty"`
}

// Cache keeps recent orders in memory.
type Cache struct {
	mu    sync.Mutex
	items map[string]Order
}

// NewCache returns an empty cache.
// FIX 3: make the map; writing to a nil map panics.
func NewCache() *Cache {
	return &Cache{items: make(map[string]Order)}
}

// Put stores an order.
func (c *Cache) Put(o Order) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[o.ID] = o
}

// Get returns an order and whether it was found.
func (c *Cache) Get(id string) (Order, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	o, ok := c.items[id]
	return o, ok
}

// Server holds the handlers' shared state.
type Server struct {
	cache *Cache

	mu   sync.Mutex     // FIX 1: guards hits
	hits map[string]int // requests per path, for GET /stats

	lookupPrice func(item string) int
}

// NewServer wires a Server with a real (slow) price lookup.
func NewServer() *Server {
	return &Server{
		cache: NewCache(),
		hits:  map[string]int{},
		lookupPrice: func(item string) int {
			time.Sleep(200 * time.Millisecond)
			return 100
		},
	}
}

// Hits returns how many requests hit path.
func (s *Server) Hits(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits[path]
}

func (s *Server) count(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.hits[r.URL.Path]++
		s.mu.Unlock()
		next.ServeHTTP(w, r)
	})
}

// PriceWithTimeout returns the price of item, or ctx's error.
// FIX 2: a buffer of 1 lets the worker finish its send and exit even when
// nobody is listening any more.
func (s *Server) PriceWithTimeout(ctx context.Context, item string) (int, error) {
	ch := make(chan int, 1)
	go func() {
		ch <- s.lookupPrice(item)
	}()
	select {
	case p := <-ch:
		return p, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

// Routes returns the HTTP handler.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		var o Order
		if err := json.NewDecoder(r.Body).Decode(&o); err != nil || o.ID == "" {
			http.Error(w, `{"error":"bad order"}`, http.StatusBadRequest)
			return
		}
		s.cache.Put(o)
		w.WriteHeader(http.StatusCreated)
	})
	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		o, ok := s.cache.Get(r.PathValue("id"))
		if !ok {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(o)
	})
	mux.HandleFunc("GET /price/{item}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 50*time.Millisecond)
		defer cancel()
		p, err := s.PriceWithTimeout(ctx, r.PathValue("item"))
		if err != nil {
			http.Error(w, `{"error":"pricing timed out"}`, http.StatusGatewayTimeout)
			return
		}
		json.NewEncoder(w).Encode(map[string]int{"price": p})
	})
	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	return s.count(mux)
}
