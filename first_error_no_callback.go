package gogroup

import (
	"context"
)

type GoErrorFn func(ctx context.Context) error

type firstErrorNoCallback struct {
	wg *group[struct{}]

	// err holds the first error returned by any task. It is written
	// by the collector goroutine inside the callback passed to New and
	// is guaranteed to be visible only after Wait() returns, which
	// happens after the collector has finished and closed collectDone.
	err error
}

func FirstErrorNoCallback(opts ...Option) *firstErrorNoCallback {
	firstErr := firstErrorNoCallback{}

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

func (fe *firstErrorNoCallback) Go(task GoErrorFn) {
	fe.wg.Go(func(ctx context.Context) (struct{}, error) {
		err := task(ctx)

		return struct{}{}, err
	})
}

func (fe *firstErrorNoCallback) Wait() error {
	fe.wg.Wait()

	return fe.err
}
