package gogroup

import (
	"sync"
)

type GoFn[T any] func() (T, error)

type ErrPair[T any] struct {
	Value T
	Err   error
}

type group[T any] struct {
	wg          sync.WaitGroup
	errPairChan chan ErrPair[T]
}

func New[T any]() *group[T] {
	return &group[T]{
		errPairChan: make(chan ErrPair[T]),
	}
}

func (g *group[T]) Go(fn GoFn[T]) {
	g.wg.Go(func() {
		val, err := fn()
		g.errPairChan <- ErrPair[T]{
			Value: val,
			Err:   err,
		}
	})
}

func (g *group[T]) Wait(fn func(T, error)) {
	go func() {
		g.wg.Wait()
		close(g.errPairChan)
	}()

	for pair := range g.errPairChan {
		fn(pair.Value, pair.Err)
	}
}
