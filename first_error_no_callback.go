package gogroup

import (
	"context"
)

// GoErrorFn is a unit of work submitted to FirstErrorNoCallback. It
// receives a context and returns an error; any value produced by the
// task is discarded.
type GoErrorFn func(ctx context.Context) error

// FirstErrorNoCallbackGroup is a group without a per-task callback whose
// Wait reports the first error returned by any task. Create it with
// FirstErrorNoCallback. It is single-use: call Go for all tasks, then
// call Wait exactly once. The zero value is not usable.
type FirstErrorNoCallbackGroup struct {
	wg *Group[struct{}]

	// err holds the first error returned by any task. It is written
	// by the collector goroutine inside the callback passed to New and
	// is guaranteed to be visible only after Wait() returns, which
	// happens after the collector has finished and closed collectDone.
	err error
}

// FirstErrorNoCallback creates a group that returns the first error
// returned by any task via Wait.
//
// Tasks are submitted with Go. If a task returns an error, delivery
// stops, the group context is canceled, and Wait returns that error. If
// every task succeeds, Wait returns nil. No per-task callback is
// provided, unlike FirstError.
//
// The returned *FirstErrorNoCallbackGroup is single-use: call Go for all
// tasks, then call Wait exactly once.
func FirstErrorNoCallback(opts ...Option) *FirstErrorNoCallbackGroup {
	firstErr := FirstErrorNoCallbackGroup{}

	callbackResult := func(val struct{}, err error) bool {
		if err != nil {
			firstErr.err = err

			return false
		}

		return true
	}

	firstErr.wg = New(callbackResult, opts...)

	return &firstErr
}

// Go submits task to the group. See [Group.Go] for concurrency and
// cancellation semantics.
func (fe *FirstErrorNoCallbackGroup) Go(task GoErrorFn) {
	fe.wg.Go(func(ctx context.Context) (struct{}, error) {
		err := task(ctx)

		return struct{}{}, err
	})
}

// Wait blocks until all submitted tasks have finished and returns the
// first error returned by any of them, or nil if every task succeeded.
//
// Wait must be called exactly once, after all Go calls have completed.
func (fe *FirstErrorNoCallbackGroup) Wait() error {
	fe.wg.Wait()

	return fe.err
}
