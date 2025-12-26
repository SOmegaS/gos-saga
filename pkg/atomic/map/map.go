package atomicmap

import (
	"sync"
)

type AtomicMap[K comparable, V any] struct {
	mu sync.Mutex
	m  map[K]V
}

func NewAtomicMap[K comparable, V any]() AtomicMap[K, V] {
	return AtomicMap[K, V]{
		m: make(map[K]V),
	}
}

func (o *AtomicMap[K, V]) Set(key K, value V) {
	o.mu.Lock()
	defer o.mu.Unlock()

	o.m[key] = value
}

func (o *AtomicMap[K, V]) Get(key K) (V, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()

	value, ok := o.m[key]

	return value, ok
}
