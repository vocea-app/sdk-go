package vocea

import "context"

// Iter recorre todas las páginas de una lista. Uso:
//
//	it := c.Speech.Audios.ListAll(ctx, vocea.SpeechAudiosListParams{})
//	for it.Next() {
//		a := it.Current()
//	}
//	if err := it.Err(); err != nil { ... }
type Iter[T any] struct {
	ctx   context.Context
	fetch func(ctx context.Context) (items []T, more bool, err error)
	buf   []T
	cur   T
	done  bool
	err   error
}

func newIter[T any](ctx context.Context, fetch func(ctx context.Context) ([]T, bool, error)) *Iter[T] {
	return &Iter[T]{ctx: ctx, fetch: fetch}
}

// Next avanza al siguiente elemento, pidiendo la página siguiente cuando hace
// falta. Devuelve false al terminar o al fallar (mire Err).
func (it *Iter[T]) Next() bool {
	for len(it.buf) == 0 {
		if it.done || it.err != nil {
			return false
		}
		items, more, err := it.fetch(it.ctx)
		if err != nil {
			it.err = err
			return false
		}
		it.buf = items
		if !more {
			it.done = true
		}
	}
	it.cur, it.buf = it.buf[0], it.buf[1:]
	return true
}

// Current es el elemento al que apuntó el último Next que devolvió true.
func (it *Iter[T]) Current() T { return it.cur }

// Err es el error que detuvo la iteración, o nil si terminó bien.
func (it *Iter[T]) Err() error { return it.err }
