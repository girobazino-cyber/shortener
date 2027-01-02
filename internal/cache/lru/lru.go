package lru

import (
	"container/list"
	"sync"
)

type LRU struct {
	mu       sync.Mutex
	capacity int
	ll       *list.List // двусвязный список.
	items    map[string]*list.Element
}

type entry struct {
	code string
	url  string
}

func New(capacity int) *LRU {
	if capacity <= 0 {
		panic("lru: capacity must be positive")
	}
	return &LRU{
		capacity: capacity,
		items:    make(map[string]*list.Element),
		ll:       list.New()}
}

func (c *LRU) Get(code string) (string, bool) { // Receiver c потому что cache :)
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[code]
	if !ok {
		return "", false
	}
	c.ll.MoveToFront(el)
	e := el.Value.(*entry)
	return e.url, true
}

func (c *LRU) Set(code, url string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[code]
	if ok {
		el.Value.(*entry).url = url
		c.ll.MoveToFront(el)
		return
	}

	if c.ll.Len() >= c.capacity {
		oldest := c.ll.Back()
		e := oldest.Value.(*entry)
		delete(c.items, e.code)
		e.code = code
		e.url = url
		c.ll.MoveToFront(oldest)
		c.items[code] = oldest
		return
	}

	el = c.ll.PushFront(&entry{code: code, url: url})
	c.items[code] = el

}
