package gogroup_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/Mikhalevich/gogroup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func BenchmarkFirstErrorNoCallback(b *testing.B) {
	for b.Loop() {
		const (
			maxIterations = 10
			stopIteration = 3
		)

		group := gogroup.FirstErrorNoCallback()

		for iter := range maxIterations {
			group.Go(func(ctx context.Context) error {
				if iter == stopIteration {
					return fmt.Errorf("error at number %d", iter)
				}

				return nil
			})
		}

		//nolint:staticcheck
		if err := group.Wait(); err != nil {
		}
	}
}

// TestFirstErrorNoCallbackWaitReturnsError verifies Wait returns the first error
// returned by any task.
func TestFirstErrorNoCallbackWaitReturnsError(t *testing.T) {
	t.Parallel()

	const maxIterations = 10
	stopIteration := 3

	group := gogroup.FirstErrorNoCallback()

	for iter := range maxIterations {
		group.Go(func(ctx context.Context) error {
			if iter == stopIteration {
				return fmt.Errorf("error at number %d", iter)
			}

			return nil
		})
	}

	err := group.Wait()
	require.Error(t, err, "expected Wait to return an error")
	assert.Equal(t, fmt.Errorf("error at number %d", stopIteration).Error(), err.Error())
}

// TestFirstErrorNoCallbackNoError verifies Wait returns nil when all tasks succeed.
func TestFirstErrorNoCallbackNoError(t *testing.T) {
	t.Parallel()

	group := gogroup.FirstErrorNoCallback()

	for range 5 {
		group.Go(func(ctx context.Context) error {
			return nil
		})
	}

	assert.NoError(t, group.Wait(), "expected no error when all tasks succeed")
}

// TestFirstErrorNoCallbackCancelledContext verifies behavior when the parent
// context is canceled before any task completes.
func TestFirstErrorNoCallbackCancelledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	group := gogroup.FirstErrorNoCallback(
		gogroup.WithContext(ctx),
	)

	group.Go(func(ctx context.Context) error {
		return nil
	})

	// Context already canceled: task is dropped, no error reported.
	assert.NoError(t, group.Wait(), "expected no error when context is canceled")
}

// TestFirstErrorNoCallbackConcurrentGo verifies concurrent Go calls are safe.
func TestFirstErrorNoCallbackConcurrentGo(t *testing.T) {
	t.Parallel()

	group := gogroup.FirstErrorNoCallback()

	done := make(chan struct{})

	go func() {
		defer close(done)
		for range 10 {
			group.Go(func(ctx context.Context) error {
				return nil
			})
		}
	}()

	<-done
	assert.NoError(t, group.Wait(), "expected no error with concurrent Go calls")
}
