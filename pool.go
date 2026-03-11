package avltree

import "sync"

type pool[T any] struct {
	mu sync.Mutex
	items []T
	New func() T
}

func (p *pool[T]) Put(item ...T) {
	p.mu.Lock()
	p.items = append(p.items, item...)
	p.mu.Unlock()
}

func (p *pool[T]) Get() T {
	var i T
	p.mu.Lock()
	if len(p.items) != 0 {
		i = p.items[len(p.items)-1]
		p.items = p.items[:len(p.items)-1]
		p.mu.Unlock()
		return i
	}
	if p.New == nil {
		panic("pool.New not initialized")
	}
	i = p.New()
	p.mu.Unlock()
	return i
}
