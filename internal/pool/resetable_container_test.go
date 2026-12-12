package pool

import (
	"testing"
)

type item struct {
	value  int
	resets int
}

func (i *item) Reset() {
	i.value = 0
	i.resets++
}

func TestNew(t *testing.T) {
	if p := New[*item](nil); p == nil {
		t.Fatal("New returned nil")
	}
}

func TestPool_GetEmpty(t *testing.T) {
	p := New[*item](nil)

	// У пустого пула Get возвращает нулевое значение T (nil для указателя)
	if got := p.Get(); got != nil {
		t.Fatalf("expected zero value from empty pool, got %+v", got)
	}
}

func TestPool_PutResetsObject(t *testing.T) {
	p := New[*item](nil)
	it := &item{value: 42}

	p.Put(it)

	if it.value != 0 {
		t.Errorf("expected value reset to 0, got %d", it.value)
	}
	if it.resets != 1 {
		t.Errorf("expected Reset to be called once, got %d", it.resets)
	}
}

func TestPool_GetAfterPut(t *testing.T) {
	p := New[*item](nil)
	it := &item{value: 7}
	p.Put(it)

	got := p.Get()

	// sync.Pool не гарантирует возврат положенного объекта (например, под -race),
	// поэтому допустимы либо тот же сброшенный объект, либо нулевое значение.
	switch got {
	case nil:
	case it:
		if got.value != 0 {
			t.Errorf("reused object not reset: %+v", got)
		}
	default:
		t.Errorf("unexpected object returned: %+v", got)
	}
}

func TestPool_GetWithCustomNewFunc(t *testing.T) {
	p := New(func() *item { return &item{value: 2, resets: 3} })

	it := p.Get()

	if it.value != 2 {
		t.Errorf("expected value is 2 but got %d", it.value)
	}

	if it.resets != 3 {
		t.Errorf("expected resets is 3 but got %d", it.resets)
	}
}
