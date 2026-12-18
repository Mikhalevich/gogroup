package gogroup

// CallbackValueNoReturnFn receives the value of a successfully completed
// task submitted to a *firstError[T] group via Go. Unlike the callback
// passed to New, it returns nothing: the value delivered to the callback
// cannot stop delivery or affect what Wait returns.
type CallbackValueNoReturnFn[T any] func(val T)

type firstError[T any] struct {
	wg *group[T]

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
// The returned *firstError[T] is single-use: call Go for all tasks, then
// call Wait exactly once.
//
// Example:
//
// \tsum := 0
// \tg := gogroup.FirstError(func(val int) { sum += val })
// \tfor i := range 3 {
// \t\tg.Go(func(ctx context.Context) (int, error) { return i, nil })
// \t}
// \terr := g.Wait() // err is nil; sum == 3
func FirstError[T any](callback CallbackValueNoReturnFn[T], opts ...Option) *firstError[T] {
	firstErr := firstError[T]{}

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
// passed to FirstError in completion order. See [group.Go] for concurrency
// and cancellation semantics.
func (fe *firstError[T]) Go(task GoFn[T]) {
	fe.wg.Go(task)
}

// Wait blocks until all submitted tasks have finished and returns the
// first error returned by any of them, or nil if every task succeeded.
//
// Wait must be called exactly once, after all Go calls have completed.
func (fe *firstError[T]) Wait() error {
	fe.wg.Wait()

	return fe.err
}
