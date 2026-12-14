// Package gogroup provides a lightweight way to run goroutines
// concurrently and collect their results with structured error handling.
//
// Create a group with New, submit work with the group's Go method, and
// then call its Wait method to receive each (value, error) result pair.
// The context passed to every task is derived from the group's parent
// context, so canceling the parent cancels all running tasks.
package gogroup

import (
	"context"
	"sync"
)

// GoFn is a unit of work submitted to a group for execution by its Go
// method.
//
// A GoFn runs in its own goroutine and receives the group's context,
// which is canceled when the parent context is canceled or when Wait
// returns. Implementations should stop working and return promptly
// when ctx is done, for example by selecting on ctx.Done().
//
// The returned value and error are reported to the Wait callback,
// unless the context is canceled before the result can be delivered.
type GoFn[T any] func(ctx context.Context) (T, error)

// ErrPair bundles the value and error returned by a single GoFn so
// that they travel together from the task goroutine to Wait.
type ErrPair[T any] struct {
	// Value is the value returned by the task.
	Value T

	// Err is the error returned by the task. It is nil if the task
	// completed successfully.
	Err error
}

type CallbackFn[T any] func(val T, err error) bool

// group manages a set of goroutines started with Go and collects
// their results in Wait.
//
// A group is created by New and is single-use: all Go calls must
// complete before Wait is called, and Wait must be called at most
// once. The zero value is not usable.
type group[T any] struct {
	// wg tracks the goroutines started by Go.
	wg sync.WaitGroup

	// errPairChan carries results from Go goroutines to Wait. It is
	// closed once wg reaches zero.
	errPairChan chan ErrPair[T]

	// ctx is the context passed to every task. It is derived from
	// the group's parent context.
	ctx context.Context //nolint:containedctx

	// ctxCancelFn cancels ctx. It is called when Wait returns.
	ctxCancelFn context.CancelFunc

	limitChan chan struct{}
}

// New creates a new group for tasks producing results of type T.
//
// By default the group's context is derived from
// context.Background(). Pass a [WithContext] option to derive it from
// a different parent context instead.
//
// Typical usage is to submit tasks with Go and then collect their
// results by calling Wait exactly once:
//
//	g := New[int]()
//	g.Go(func(ctx context.Context) (int, error) { return 42, nil })
//	g.Wait(func(val int, err error) bool {
//		fmt.Println(val, err)
//		return true
//	})
//
// New derives a cancellable context from the parent context. That
// context is canceled when the parent is canceled or when Wait
// returns.
func New[T any](callback CallbackFn[T], opts ...Option) *group[T] {
	groupOpts := options{
		parentCtx: context.Background(),
	}

	for _, opt := range opts {
		opt(&groupOpts)
	}

	//nolint:gosec // cancel is invoked via g.ctxCancelFn() in Wait
	ctx, cancel := context.WithCancel(groupOpts.parentCtx)

	grp := group[T]{
		wg:          sync.WaitGroup{},
		errPairChan: make(chan ErrPair[T]),
		ctx:         ctx,
		ctxCancelFn: cancel,
		limitChan:   makeLimitChan(groupOpts.limit),
	}

	go grp.collectResults(callback)

	return &grp
}

func (g *group[T]) collectResults(callback func(val T, err error) bool) {
	defer g.ctxCancelFn()

	for pair := range g.errPairChan {
		if !callback(pair.Value, pair.Err) {
			break
		}
	}
}

func makeLimitChan(limit int) chan struct{} {
	if limit > 0 {
		return make(chan struct{}, limit)
	}

	return nil
}

// Go starts a new goroutine running task and reports its result to
// the Wait callback.
//
// If the group context is already canceled when the goroutine
// starts, task is not invoked and no result is reported for it.
// Otherwise task is invoked exactly once with the group context.
//
// Go is safe to call concurrently from multiple goroutines, provided
// all calls complete before Wait is called. Results are reported to
// Wait in completion order, not in the order Go was called.
func (g *group[T]) Go(task GoFn[T]) {
	g.add()

	g.wg.Go(func() {
		defer g.done()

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

func (g *group[T]) add() {
	if g.limitChan != nil {
		g.limitChan <- struct{}{}
	}
}

func (g *group[T]) done() {
	if g.limitChan != nil {
		<-g.limitChan
	}
}

// Wait blocks until all goroutines started with Go have finished,
// invoking callback once for each reported result, in the goroutine
// that called Wait.
//
// callback must return true to keep receiving results. If callback
// returns false, Wait stops consuming results and returns without
// waiting for any remaining goroutines to finish.
//
// When Wait returns, the group's context is canceled via a deferred
// call. Consequently, on early termination any tasks still running
// observe a canceled context, and their results may be discarded
// instead of being delivered.
//
// Wait must be called exactly once, after all Go calls have completed.
func (g *group[T]) Wait() {
	g.wg.Wait()
	close(g.errPairChan)
}
