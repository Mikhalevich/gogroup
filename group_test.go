package gogroup_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Mikhalevich/gogroup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGoWaitSuccess(t *testing.T) {
	t.Parallel()

	const n = 10
	g := gogroup.New[int]()

	for i := range n {
		g.Go(func(context.Context) (int, error) {
			return i, nil
		})
	}

	got := make(map[int]bool, n)
	count := 0
	g.Wait(func(val int, err error) bool {
		assert.NoError(t, err)
		got[val] = true
		count++

		return true
	})

	assert.Equal(t, n, count, "all results should be delivered")
	assert.Len(t, got, n, "all values should be unique")
	for i := range n {
		assert.True(t, got[i], "value %d should have been delivered", i)
	}
}

func TestGoWaitError(t *testing.T) {
	t.Parallel()

	wantErr := assert.AnError
	g := gogroup.New[int]()

	g.Go(func(context.Context) (int, error) { return 0, wantErr })
	g.Go(func(context.Context) (int, error) { return 42, nil })

	var errs []error
	g.Wait(func(_ int, err error) bool {
		errs = append(errs, err)

		return true
	})

	require.Len(t, errs, 2, "both results should be delivered")
	var hasErr, hasNil bool
	for _, err := range errs {
		if err == nil {
			hasNil = true
		} else {
			require.ErrorIs(t, err, wantErr)
			hasErr = true
		}
	}
	assert.True(t, hasErr, "expected error should be delivered")
	assert.True(t, hasNil, "nil error should be delivered for successful fn")
}

func TestWaitStopsOnFalse(t *testing.T) {
	t.Parallel()

	g := gogroup.New[int]()

	for i := range 5 {
		g.Go(func(context.Context) (int, error) { return i, nil })
	}

	count := 0
	g.Wait(func(val int, err error) bool {
		count++
		assert.NoError(t, err)

		return val != 2 // stop consuming once value 2 is observed
	})

	assert.GreaterOrEqual(t, count, 1, "at least one result should be consumed")
	assert.LessOrEqual(t, count, 5, "no more than all results should be consumed")
}

func TestGoWithAlreadyCancelledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	g := gogroup.New[int](gogroup.WithContext(ctx))

	called := false
	g.Go(func(context.Context) (int, error) {
		called = true

		return 0, nil
	})

	// context is already canceled, so fn should never be invoked
	g.Wait(func(int, error) bool { return true })
	assert.False(t, called, "fn should not run when context is already canceled")
}

func TestFnReceivesCancelledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	g := gogroup.New[int](gogroup.WithContext(ctx))

	started := make(chan struct{})
	finished := make(chan struct{})
	g.Go(func(c context.Context) (int, error) {
		close(started)
		<-c.Done()
		close(finished)

		return 0, c.Err()
	})

	<-started // wait until fn is running and blocked on cancellation
	cancel()  // cancel propagates to the group's derived context

	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("fn did not finish after context cancellation")
	}
}

func TestConcurrentGoCalls(t *testing.T) {
	t.Parallel()

	g := gogroup.New[int]()

	var wg sync.WaitGroup
	const n = 20
	wg.Add(n)
	for i := range n {
		go func() {
			defer wg.Done()
			g.Go(func(context.Context) (int, error) { return i, nil })
		}()
	}
	wg.Wait()

	count := 0
	got := make(map[int]bool, n)
	g.Wait(func(val int, err error) bool {
		assert.NoError(t, err)
		got[val] = true
		count++

		return true
	})

	assert.Equal(t, n, count)
	assert.Len(t, got, n)
}
