package gogroup

type CallbackValueNoReturnFn[T any] func(val T)

type firstError[T any] struct {
	wg  *group[T]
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
