// Package lru implements an LRU cache.
package lru

import (
	"log"
	"sync"
)

// Elem is an element of a linked list.
type Elem[K comparable, V any] struct {
	Next, Prev *Elem[K, V]
	K          K
	V          V
}

// List represents a doubly linked list.
type List[K comparable, V any] struct {
	Root *Elem[K, V]
	Size int
}

// Init initializes or clears list l.
func (l *List[K, V]) Init() *List[K, V] {
	root := Elem[K, V]{}
	root.Prev = &root
	root.Next = &root
	l.Root = &root
	l.Size = 0
	return l
}

// Insert inserts e after root, increments l's size, and returns e.
func (l *List[K, V]) Insert(e *Elem[K, V]) *Elem[K, V] {
	e.Prev = l.Root
	e.Next = l.Root.Next
	e.Prev.Next = e
	e.Next.Prev = e
	l.Size++
	return e
}

// Remove removes e from its list, decrements l's size.
func (l *List[K, V]) Remove(e *Elem[K, V]) {
	e.Prev.Next = e.Next
	e.Next.Prev = e.Prev
	e.Prev = nil // Avoid memory leaks
	e.Next = nil // Avoid memory leaks
	l.Size--
}

// Update e to next to root.
func (l *List[K, V]) Update(e *Elem[K, V]) {
	if l.Root.Next == e {
		return
	}
	e.Prev.Next = e.Next
	e.Next.Prev = e.Prev
	e.Prev = l.Root
	e.Next = l.Root.Next
	e.Prev.Next = e
	e.Next.Prev = e
}

func validateKey[K comparable](k K) {
	if k != k {
		log.Panicln("lru: key must equal itself")
	}
}

// LruUnsafe is an LRU cache that is not safe for concurrent access. Key operations panic if a key is not equal to
// itself, such as a floating-point NaN.
type LruUnsafe[K comparable, V any] struct {
	// Drop is called automatically when an elem is deleted.
	Drop func(k K, v V)
	// Size is the maximum number of cache entries before an item is evicted.
	Size int
	List *List[K, V]
	C    map[K]*Elem[K, V]
}

// Del removes the provided key from the cache.
func (l *LruUnsafe[K, V]) Del(k K) {
	validateKey(k)
	if e, ok := l.C[k]; ok {
		l.Drop(k, e.V)
		delete(l.C, k)
		l.List.Remove(e)
	}
}

// GetExists looks up a key's value from the cache.
func (l *LruUnsafe[K, V]) Get(k K) (v V, ok bool) {
	validateKey(k)
	var e *Elem[K, V]
	e, ok = l.C[k]
	if ok {
		l.List.Update(e)
		v = e.V
	}
	return
}

// GetOrWith looks up a key's value from the cache, or computes it using the provided function if it doesn't exist.
func (l *LruUnsafe[K, V]) GetOrWith(k K, f func() V) (v V) {
	validateKey(k)
	if e, ok := l.C[k]; ok {
		l.List.Update(e)
		return e.V
	}
	v = f()
	l.Set(k, v)
	return
}

// Get looks up a key's value from the cache.
func (l *LruUnsafe[K, V]) GetOrZero(k K) (v V) {
	v, _ = l.Get(k)
	return
}

// Has returns true if a key exists.
func (l *LruUnsafe[K, V]) Has(k K) bool {
	validateKey(k)
	_, b := l.C[k]
	return b
}

// Len returns the number of items in the cache.
func (l *LruUnsafe[K, V]) Len() int {
	return l.List.Size
}

// Set adds a value to the cache.
func (l *LruUnsafe[K, V]) Set(k K, v V) {
	validateKey(k)
	if e, ok := l.C[k]; ok {
		l.List.Update(e)
		e.K = k
		e.V = v
		return
	}
	if l.List.Size == l.Size {
		l.Del(l.List.Root.Prev.K)
	}
	l.C[k] = l.List.Insert(&Elem[K, V]{K: k, V: v})
}

// NewUnsafe returns a new LRU cache that is not safe for concurrent access.
func NewUnsafe[K comparable, V any](size int) *LruUnsafe[K, V] {
	if size <= 0 {
		log.Panicln("lru: size must be greater than zero")
	}
	return &LruUnsafe[K, V]{
		Drop: func(k K, v V) {},
		Size: size,
		List: new(List[K, V]).Init(),
		C:    map[K]*Elem[K, V]{},
	}
}

// Lru is an LRU cache whose methods are safe for concurrent access. Direct access to the embedded cache or its fields
// requires external synchronization.
type Lru[K comparable, V any] struct {
	U *LruUnsafe[K, V]
	M *sync.Mutex
}

// Del removes the provided key from the cache.
func (l *Lru[K, V]) Del(k K) {
	l.M.Lock()
	defer l.M.Unlock()
	l.U.Del(k)
}

// GetExists looks up a key's value from the cache.
func (l *Lru[K, V]) Get(k K) (v V, ok bool) {
	l.M.Lock()
	defer l.M.Unlock()
	return l.U.Get(k)
}

func (l *Lru[K, V]) GetOrWith(k K, f func() V) (v V) {
	l.M.Lock()
	defer l.M.Unlock()
	return l.U.GetOrWith(k, f)
}

// Get looks up a key's value from the cache.
func (l *Lru[K, V]) GetOrZero(k K) (v V) {
	l.M.Lock()
	defer l.M.Unlock()
	return l.U.GetOrZero(k)
}

// Has returns true if a key exists.
func (l *Lru[K, V]) Has(k K) bool {
	l.M.Lock()
	defer l.M.Unlock()
	return l.U.Has(k)
}

// Len returns the number of items in the cache.
func (l *Lru[K, V]) Len() int {
	l.M.Lock()
	defer l.M.Unlock()
	return l.U.Len()
}

// Set adds a value to the cache.
func (l *Lru[K, V]) Set(k K, v V) {
	l.M.Lock()
	defer l.M.Unlock()
	l.U.Set(k, v)
}

// New returns a new LRU cache whose methods are safe for concurrent access.
func New[K comparable, V any](size int) *Lru[K, V] {
	return &Lru[K, V]{
		U: NewUnsafe[K, V](size),
		M: &sync.Mutex{},
	}
}
