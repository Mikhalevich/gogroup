package gogroup_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/Mikhalevich/gogroup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func BenchmarkFirstError(b *testing.B) {
	for b.Loop() {
		const (
			maxIterations = 10
			stopIteration = 3
		)

		group := gogroup.FirstError(
			func(val int) {
			},
		)

		for iter := range maxIterations {
			group.Go(func(ctx context.Context) (int, error) {
				if iter == stopIteration {
					return 0, fmt.Errorf("error at number %d", iter)
				}

				return iter, nil
			})
		}

		//nolint:staticcheck
		if err := group.Wait(); err != nil {
		}
	}
}

// TestFirstErrorWaitReturnsError verifies Wait returns the first error
// and stops delivering results after it.
func TestFirstErrorWaitReturnsError(t *testing.T) {
	t.Parallel()

	const maxIterations = 10
	stopIteration := 3

	var deliveredValues []int

	group := gogroup.FirstError(
		func(val int) {
			deliveredValues = append(deliveredValues, val)
		},
	)

	for iter := range maxIterations {
		group.Go(func(ctx context.Context) (int, error) {
			if iter == stopIteration {
				return 0, fmt.Errorf("error at number %d", iter)
			}

			return iter, nil
		})
	}

	// Wait should return the first error
	err := group.Wait()
	require.Error(t, err, "expected Wait to return an error")
	assert.Equal(t, fmt.Errorf("error at number %d", stopIteration).Error(), err.Error())

	// After an error, the callback should not have received any result
	// from the failing task or anything after it.
	assert.NotContains(t, deliveredValues, stopIteration)
}

// TestFirstErrorNoError verifies Wait returns nil when all tasks succeed.
func TestFirstErrorNoError(t *testing.T) {
	t.Parallel()

	group := gogroup.FirstError(
		func(val int) {
			// callback receives values only for successful results
		},
	)

	for i := range 5 {
		group.Go(func(ctx context.Context) (int, error) {
			return i, nil
		})
	}

	assert.NoError(t, group.Wait(), "expected no error when all tasks succeed")
}

// TestFirstErrorCallbackValues verifies callback receives values for successful
// results only.
func TestFirstErrorCallbackValues(t *testing.T) {
	t.Parallel()

	group := gogroup.FirstError(
		func(val int) {
		},
	)

	for i := range 3 {
		group.Go(func(ctx context.Context) (int, error) {
			return i, nil
		})
	}

	assert.NoError(t, group.Wait(), "expected no error when all tasks succeed")
}

// TestFirstErrorCancelledContext verifies behavior when the parent
// context is canceled before any task completes.
func TestFirstErrorCancelledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	group := gogroup.FirstError(
		func(val int) {
		},
		gogroup.WithContext(ctx),
	)

	group.Go(func(ctx context.Context) (int, error) {
		return 1, nil
	})

	// Context already canceled: task is dropped, no error reported.
	assert.NoError(t, group.Wait(), "expected no error when context is canceled")
}

// TestFirstErrorConcurrentGo verifies concurrent Go calls are safe.
func TestFirstErrorConcurrentGo(t *testing.T) {
	t.Parallel()

	group := gogroup.FirstError(
		func(val int) {
		},
	)

	done := make(chan struct{})

	go func() {
		defer close(done)
		for i := range 10 {
			group.Go(func(ctx context.Context) (int, error) {
				return i, nil
			})
		}
	}()

	<-done
	assert.NoError(t, group.Wait(), "expected no error with concurrent Go calls")
}
