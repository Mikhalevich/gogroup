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
	got := make(map[int]bool, n)
	count := 0
	g := gogroup.New(func(val int, err error) bool {
		assert.NoError(t, err)
		got[val] = true
		count++

		return true
	})

	for i := range n {
		g.Go(func(context.Context) (int, error) {
			return i, nil
		})
	}

	g.Wait()

	assert.Equal(t, n, count, "all results should be delivered")
	assert.Len(t, got, n, "all values should be unique")
	for i := range n {
		assert.True(t, got[i], "value %d should have been delivered", i)
	}
}

func TestGoWaitError(t *testing.T) {
	t.Parallel()

	wantErr := assert.AnError

	var errs []error
	g := gogroup.New(func(_ int, err error) bool {
		errs = append(errs, err)

		return true
	})

	g.Go(func(context.Context) (int, error) { return 0, wantErr })
	g.Go(func(context.Context) (int, error) { return 42, nil })

	g.Wait()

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

	count := 0
	sawTwo := false
	g := gogroup.New(func(val int, err error) bool {
		count++
		assert.NoError(t, err)

		if val == 2 {
			sawTwo = true
		}

		return val != 2 // stop consuming once value 2 is observed
	})

	for i := range 5 {
		g.Go(func(context.Context) (int, error) { return i, nil })
	}

	g.Wait()

	assert.GreaterOrEqual(t, count, 1, "at least one result should be consumed")
	assert.LessOrEqual(t, count, 5, "no more than all results should be consumed")
	assert.True(t, sawTwo, "value 2 should have been delivered before stopping")
}

func TestGoWithAlreadyCancelledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	callbacks := 0
	g := gogroup.New(
		func(int, error) bool {
			callbacks++

			return true
		},
		gogroup.WithContext(ctx),
	)

	called := false
	g.Go(func(context.Context) (int, error) {
		called = true

		return 0, nil
	})

	// context is already canceled, so fn should never be invoked
	g.Wait()
	assert.False(t, called, "fn should not run when context is already canceled")
	assert.Zero(t, callbacks, "no result should be reported when context is already canceled")
}

func TestFnReceivesCancelledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	g := gogroup.New(
		func(int, error) bool { return true },
		gogroup.WithContext(ctx),
	)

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

	g.Wait()
}

func TestConcurrentGoCalls(t *testing.T) {
	t.Parallel()

	const n = 20

	count := 0
	got := make(map[int]bool, n)
	g := gogroup.New(func(val int, err error) bool {
		assert.NoError(t, err)
		got[val] = true
		count++

		return true
	})

	var wg sync.WaitGroup
	wg.Add(n)
	for i := range n {
		go func() {
			defer wg.Done()
			g.Go(func(context.Context) (int, error) { return i, nil })
		}()
	}
	wg.Wait()

	g.Wait()

	assert.Equal(t, n, count)
	assert.Len(t, got, n)
}
