package cache

import (
	"sync"

	"jsonpath-eval/internal/parser"
)

type LRU struct {
	mu      sync.Mutex
	cap     int
	entries map[string]*lruEntry
	head    *lruEntry
	tail    *lruEntry
}

type lruEntry struct {
	key   string
	query parser.Query
	prev  *lruEntry
	next  *lruEntry
}

func NewLRU(capacity int) *LRU {
	if capacity <= 0 {
		capacity = 128
	}
	return &LRU{
		cap:     capacity,
		entries: make(map[string]*lruEntry, capacity),
	}
}

func (l *LRU) GetLRU(pathExpr string) (parser.Query, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[pathExpr]
	if !ok {
		return parser.Query{}, false
	}
	l.moveToFront(e)
	return e.query, true
}

func (l *LRU) PutLRU(pathExpr string, q parser.Query) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if e, ok := l.entries[pathExpr]; ok {
		e.query = q
		l.moveToFront(e)
		return
	}

	e := &lruEntry{key: pathExpr, query: q}
	l.entries[pathExpr] = e
	l.pushFront(e)

	if len(l.entries) > l.cap {
		l.evict()
	}
}

func (l *LRU) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}

func (l *LRU) Cap() int {
	return l.cap
}

func (l *LRU) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = make(map[string]*lruEntry, l.cap)
	l.head = nil
	l.tail = nil
}

func (l *LRU) Keys() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var keys []string
	for e := l.head; e != nil; e = e.next {
		keys = append(keys, e.key)
	}
	return keys
}

func (l *LRU) moveToFront(e *lruEntry) {
	if e == l.head {
		return
	}
	l.unlink(e)
	l.pushFront(e)
}

func (l *LRU) pushFront(e *lruEntry) {
	e.prev = nil
	e.next = l.head
	if l.head != nil {
		l.head.prev = e
	}
	l.head = e
	if l.tail == nil {
		l.tail = e
	}
}

func (l *LRU) unlink(e *lruEntry) {
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		l.head = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		l.tail = e.prev
	}
}

func (l *LRU) evict() {
	if l.tail == nil {
		return
	}
	e := l.tail
	l.unlink(e)
	delete(l.entries, e.key)
}
