// Package pool содержит generic-пул переиспользуемых объектов.
package pool

import (
	"sync"
)

// Resetter — объект, который умеет сбрасывать себя в начальное состояние.
type Resetter interface {
	Reset()
}

// Pool — потокобезопасный пул объектов одного типа T.
type Pool[T Resetter] struct {
	pool sync.Pool
}

// New создаёт пустой Pool.
func New[T Resetter]() *Pool[T] {
	return &Pool[T]{
		pool: sync.Pool{
			New: func() any {
				var zero T
				return zero
			},
		},
	}
}

// Get возвращает объект из пула (или новый, если пул пуст).
func (p *Pool[T]) Get() T {
	return p.pool.Get().(T)
}

// Put сбрасывает объект методом Reset() и помещает его обратно в пул.
func (p *Pool[T]) Put(x T) {
	x.Reset()
	p.pool.Put(x)
}
