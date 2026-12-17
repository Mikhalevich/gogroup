package gogroup

type CallbackValueNoReturnFn[T any] func(val T)

type firstError[T any] struct {
	wg *group[T]

	// err holds the first error returned by any task. It is written
	// by the collector goroutine inside the callback passed to New and
	// is guaranteed to be visible only after Wait() returns, which
	// happens after the collector has finished and closed collectDone.
	err error
}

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

func (fe *firstError[T]) Go(task GoFn[T]) {
	fe.wg.Go(task)
}

func (fe *firstError[T]) Wait() error {
	fe.wg.Wait()

	return fe.err
}
