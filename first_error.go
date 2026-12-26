package gogroup

// CallbackValueNoReturnFn receives the value of a successfully completed
// task submitted to a *FirstErrorGroup[T] via Go. Unlike the callback
// passed to New, it returns nothing: the value delivered to the callback
// cannot stop delivery or affect what Wait returns.
type CallbackValueNoReturnFn[T any] func(val T)

// FirstErrorGroup is a group whose Wait reports the first error
// returned by any task. Create it with FirstError. It is single-use:
// call Go for all tasks, then call Wait exactly once. The zero value
// is not usable.
type FirstErrorGroup[T any] struct {
	wg *Group[T]

	// err holds the first error returned by any task. It is written
	// by the collector goroutine inside the callback passed to New and
	// is guaranteed to be visible only after Wait() returns, which
	// happens after the collector has finished and closed collectDone.
	err error
}

// FirstError creates a group that returns the first error returned by any
// of its tasks via Wait.
//
// Tasks are submitted with Go. For each task that completes successfully,
// callback is invoked with its value, in completion order. If a task
// returns an error, delivery stops, the group context is canceled, and
// Wait returns that error. If every task succeeds, Wait returns nil.
//
// The returned *FirstErrorGroup[T] is single-use: call Go for all tasks, then
// call Wait exactly once.
func FirstError[T any](callback CallbackValueNoReturnFn[T], opts ...Option) *FirstErrorGroup[T] {
	firstErr := FirstErrorGroup[T]{}

	callbackResult := func(val T, err error) bool {
		if err != nil {
			firstErr.err = err

			return false
		}

		if callback != nil {
			callback(val)
		}

		return true
	}

	firstErr.wg = New(callbackResult, opts...)

	return &firstErr
}

// Go submits task to the group. Results are delivered to the callback
// passed to FirstError in completion order. See [Group.Go] for concurrency
// and cancellation semantics.
func (fe *FirstErrorGroup[T]) Go(task GoFn[T]) {
	fe.wg.Go(task)
}

// Wait blocks until all submitted tasks have finished and returns the
// first error returned by any of them, or nil if every task succeeded.
//
// Wait must be called exactly once, after all Go calls have completed.
func (fe *FirstErrorGroup[T]) Wait() error {
	fe.wg.Wait()

	return fe.err
}
