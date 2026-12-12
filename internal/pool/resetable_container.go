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
func New[T Resetter](newFunc func() T) *Pool[T] {

	if newFunc == nil {
		newFunc = func() T {
			var zero T
			return zero
		}
	}

	return &Pool[T]{
		pool: sync.Pool{
			New: func() any { return newFunc() },
		},
	}
}

// Get возвращает объект из пула (или новый, если пул пуст).
func (p *Pool[T]) Get() T {
	return p.pool.Get().(T)
}

// Put сбрасывает объект методом Reset() и помещает его обратно в пул.
//
// Передавать nil (nil-указатель, nil-интерфейс и т.п.) нельзя: Reset() будет
// вызван на нулевом получателе, что приводит к панике.
func (p *Pool[T]) Put(x T) {
	x.Reset()
	p.pool.Put(x)
}
