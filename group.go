// Package gogroup provides a lightweight way to run goroutines
// concurrently and collect their results with structured error handling.
//
// Create a group with New, passing it a callback that receives each
// (value, error) result pair, submit work with the group's Go method,
// and then call its Wait method to block until all work is done.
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
// which is canceled when the parent context is canceled or when the
// group finishes (see Wait). Implementations should stop working and
// return promptly when ctx is done, for example by selecting on
// ctx.Done().
//
// The returned value and error are reported to the callback passed
// to New, unless the context is canceled before the result can be
// delivered.
type GoFn[T any] func(ctx context.Context) (T, error)

// Result bundles the value and error returned by a single GoFn so
// that they travel together from the task goroutine to the callback
// passed to New.
type Result[T any] struct {
	// Value is the value returned by the task.
	Value T

	// Err is the error returned by the task. It is nil if the task
	// completed successfully.
	Err error
}

// CallbackFn receives the result of each completed task. It reports
// whether more results should be delivered: returning true keeps
// receiving them, while returning false stops delivery, cancels the
// group context, and discards any results that arrive afterwards.
type CallbackFn[T any] func(val T, err error) bool

// Group manages a set of goroutines started with Go and collects
// their results via the callback passed to New.
//
// A group is single-use: all Go calls must complete before Wait is
// called, and Wait must be called at most once.
//
// The zero value is ready to use: it behaves like the group returned
// by New with a nil callback and no options, so tasks run but their
// results are discarded. Use New to supply a callback or options such
// as [WithContext], [WithLimit], and [WithCapacity].
type Group[T any] struct {
	// wg tracks the goroutines started by Go.
	wg sync.WaitGroup

	// resultChan carries results from Go goroutines to the collector.
	// It is closed by Wait once wg reaches zero.
	resultChan chan Result[T]

	// ctx is the context passed to every task. It is derived from
	// the group's parent context.
	ctx context.Context //nolint:containedctx

	// ctxCancelFn cancels ctx. It is called when the collector
	// returns, after the last delivered result (or early
	// termination); see startCollector.
	ctxCancelFn context.CancelFunc

	// limitChan holds one token per running task when a concurrency
	// limit is set. It is nil for unlimited concurrency.
	limitChan chan struct{}

	// collectDone is closed when startCollector returns: after the
	// callback has been invoked for the last delivered result (or has
	// requested early termination) and the group context is canceled.
	// Wait blocks on it so that it does not return before the callback
	// has processed the final result.
	collectDone chan struct{}

	// initOnce ensures the group is initialized, and the collector
	// goroutine started, at most once, on the first Go or Wait call
	// (see initGroup).
	initOnce sync.Once

	// opts holds the options passed to New; they are applied lazily by
	// initGroup.
	opts []Option

	// callback is the result handler passed to New. It is stored so
	// the collector goroutine can be started lazily; if nil, initGroup
	// replaces it with a no-op callback that accepts every result.
	callback CallbackFn[T]
}

// New creates a new group for tasks producing results of type T. The
// callback is invoked with each task's result, in a collector
// goroutine started on the first Go or Wait call, until it returns
// false.
//
// A nil callback is allowed: results are then silently discarded, as
// if a callback that always returned true had been supplied.
//
// By default the group's context is derived from
// context.Background(). Pass a [WithContext] option to derive it from
// a different parent context instead.
//
// Typical usage is to pass a callback to New, submit tasks with Go,
// and then call Wait exactly once:
//
//	g := New(func(val int, err error) bool {
//		fmt.Println(val, err)
//		return true
//	})
//	g.Go(func(ctx context.Context) (int, error) { return 42, nil })
//	g.Wait()
//
// New derives a cancellable context from the parent context. That
// context is canceled when the parent is canceled or when the group
// finishes (see Wait).
//
// The group is single-use: Wait must be called exactly once, after
// all Go calls have completed. Not calling Wait leaks the derived
// context (and, once a Go call has been made, the collector
// goroutine).
func New[T any](callback CallbackFn[T], opts ...Option) *Group[T] {
	return &Group[T]{
		opts:     opts,
		callback: callback,
	}
}

// initGroup lazily initializes the group on first use: it applies the
// options passed to New, creates the group context and result channel,
// installs a no-op callback if g.callback is nil, and starts the
// collector goroutine. It is called from Go and Wait so that merely
// constructing a group does not spawn a goroutine.
func (g *Group[T]) initGroup() {
	g.initOnce.Do(func() {
		groupOpts := options{
			parentCtx: context.Background(),
		}

		for _, opt := range g.opts {
			opt(&groupOpts)
		}

		//nolint:gosec // cancel is invoked via g.ctxCancelFn() in startCollector
		ctx, cancel := context.WithCancel(groupOpts.parentCtx)

		g.resultChan = make(chan Result[T], groupOpts.capacity)
		g.ctx = ctx
		g.ctxCancelFn = cancel
		g.limitChan = makeLimitChan(groupOpts.limit)
		g.collectDone = make(chan struct{})

		// No callback was supplied: install a no-op that accepts and
		// discards every result.
		if g.callback == nil {
			g.callback = func(val T, err error) bool {
				return true
			}
		}

		go g.startCollector()
	})
}

// startCollector is the body of the collector goroutine started by
// initGroup. It delivers results from resultChan to the callback until
// the callback returns false or resultChan is closed by Wait, then
// cancels the group context and closes collectDone.
func (g *Group[T]) startCollector() {
	defer close(g.collectDone)
	defer g.ctxCancelFn()

	for pair := range g.resultChan {
		if !g.callback(pair.Value, pair.Err) {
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
// the callback passed to New.
//
// If the group context is already canceled when the goroutine
// starts, task is not invoked and no result is reported for it.
// Otherwise task is invoked exactly once with the group context.
//
// Go is safe to call concurrently from multiple goroutines, provided
// all calls complete before Wait is called. Results are reported to
// the callback in completion order, not in the order Go was called.
//
// With a concurrency limit (see WithLimit), Go blocks until a slot
// frees up. Blocking stops — and the task is dropped without being
// invoked or reported — if the group context is canceled while Go is
// waiting for a slot.
func (g *Group[T]) Go(task GoFn[T]) {
	g.initGroup()

	if !g.add() {
		return
	}

	g.wg.Go(func() {
		defer g.done()

		select {
		case <-g.ctx.Done():
			return
		default:
		}

		val, err := task(g.ctx)

		select {
		case g.resultChan <- Result[T]{
			Value: val,
			Err:   err,
		}:
		case <-g.ctx.Done():
		}
	})
}

// add acquires a concurrency slot. With no limit it always succeeds.
// With a limit it blocks until a slot frees up or the group context
// is canceled; in the latter case it returns false and the caller
// must drop the task without spawning a goroutine. The matching done
// call is made by the task goroutine when it exits.
func (g *Group[T]) add() bool {
	if g.limitChan == nil {
		return true
	}

	select {
	case g.limitChan <- struct{}{}:
		return true
	case <-g.ctx.Done():
		return false
	}
}

func (g *Group[T]) done() {
	if g.limitChan != nil {
		<-g.limitChan
	}
}

// Wait blocks until all goroutines started with Go have finished and
// the callback passed to New has processed the last delivered result.
// It does not return before the final callback invocation completes,
// so any state written by the callback is safe to read afterwards.
//
// If the callback returns false, no further results are delivered and
// the group context is canceled, but Wait still returns only once any
// remaining goroutines have finished. Consequently, on early
// termination any tasks still running observe a canceled context,
// and their results are discarded instead of being delivered.
//
// Wait must be called exactly once, after all Go calls have completed.
func (g *Group[T]) Wait() {
	g.initGroup()

	g.wg.Wait()
	close(g.resultChan)
	<-g.collectDone
}
