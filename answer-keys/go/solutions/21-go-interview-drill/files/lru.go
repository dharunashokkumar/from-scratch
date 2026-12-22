package drill

import "container/list"

// LRU is an O(1) least-recently-used cache.
type LRU struct {
	capacity int
	ll       *list.List
	items    map[string]*list.Element
}

type entry struct {
	key string
	val int
}

// NewLRU returns an empty cache.
func NewLRU(capacity int) *LRU {
	return &LRU{capacity: capacity, ll: list.New(), items: make(map[string]*list.Element)}
}

// Get returns the value and marks key as most recently used.
func (c *LRU) Get(key string) (int, bool) {
	e, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.ll.MoveToFront(e)
	return e.Value.(*entry).val, true
}

// Put inserts or updates key.
func (c *LRU) Put(key string, val int) {
	if e, ok := c.items[key]; ok {
		e.Value.(*entry).val = val
		c.ll.MoveToFront(e)
		return
	}
	c.items[key] = c.ll.PushFront(&entry{key: key, val: val})
	if c.ll.Len() > c.capacity {
		oldest := c.ll.Back()
		c.ll.Remove(oldest)
		delete(c.items, oldest.Value.(*entry).key)
	}
}

// Len returns the number of keys.
func (c *LRU) Len() int { return c.ll.Len() }

// Keys returns the keys from most to least recently used.
func (c *LRU) Keys() []string {
	keys := make([]string, 0, c.ll.Len())
	for e := c.ll.Front(); e != nil; e = e.Next() {
		keys = append(keys, e.Value.(*entry).key)
	}
	return keys
}
