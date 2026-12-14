package gogroup

import (
	"context"
	"sync"
)

type GoFn[T any] func(ctx context.Context) (T, error)

type ErrPair[T any] struct {
	Value T
	Err   error
}

type group[T any] struct {
	wg          sync.WaitGroup
	errPairChan chan ErrPair[T]
	ctx         context.Context //nolint:containedctx
	ctxCancelFn context.CancelFunc
}

func New[T any](opts ...Option) *group[T] {
	groupOpts := options{
		parentCtx: context.Background(),
	}

	for _, opt := range opts {
		opt(&groupOpts)
	}

	//nolint:gosec // cancel is invoked via g.ctxCancelFn() in Wait
	ctx, cancel := context.WithCancel(groupOpts.parentCtx)

	return &group[T]{
		wg:          sync.WaitGroup{},
		errPairChan: make(chan ErrPair[T]),
		ctx:         ctx,
		ctxCancelFn: cancel,
	}
}

func (g *group[T]) Go(task GoFn[T]) {
	g.wg.Go(func() {
		select {
		case <-g.ctx.Done():
			return
		default:
		}

		val, err := task(g.ctx)

		select {
		case g.errPairChan <- ErrPair[T]{
			Value: val,
			Err:   err,
		}:
		case <-g.ctx.Done():
		}
	})
}

func (g *group[T]) Wait(callback func(T, error) bool) {
	go func() {
		g.wg.Wait()
		close(g.errPairChan)
	}()

	defer g.ctxCancelFn()

	for pair := range g.errPairChan {
		if !callback(pair.Value, pair.Err) {
			break
		}
	}
}
