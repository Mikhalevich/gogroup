package gogroup_test

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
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

	// The callback stops delivery at value 2. Tasks are chained so
	// task i cannot finish until value i-1 has been delivered,
	// making delivery order and count deterministic: values 0, 1, 2
	// are delivered, then delivery stops.
	const n = 5

	delivered := make([]chan struct{}, n)
	for i := range delivered {
		delivered[i] = make(chan struct{})
	}

	count := 0
	stopped := false
	g := gogroup.New(func(val int, err error) bool {
		assert.False(t, stopped, "callback invoked after it returned false")
		require.NoError(t, err)
		assert.Equal(t, count, val, "results should be delivered in submission order")
		count++
		close(delivered[val])

		if val == 2 {
			stopped = true
		}

		return val != 2 // stop consuming once value 2 is observed
	})

	for i := range n {
		g.Go(func(ctx context.Context) (int, error) {
			if i > 0 {
				select {
				case <-delivered[i-1]: // previous result delivered
				case <-ctx.Done():
					return 0, ctx.Err()
				}
			}

			return i, nil
		})
	}

	g.Wait()

	assert.True(t, stopped, "value 2 should have stopped delivery")
	assert.Equal(t, 3, count, "values 0, 1, 2 should be delivered before stopping")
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

func TestWithLimitCapsConcurrency(t *testing.T) {
	t.Parallel()

	const (
		limit = 3
		n     = 12
	)

	var current, maxSeen atomic.Int64

	count := 0
	g := gogroup.New(
		func(_ int, err error) bool {
			assert.NoError(t, err)
			count++

			return true
		},
		gogroup.WithLimit(limit),
	)

	submitDone := make(chan struct{})
	go func() {
		defer close(submitDone)
		for range n {
			g.Go(func(ctx context.Context) (int, error) {
				cur := current.Add(1)
				for {
					old := maxSeen.Load()
					if cur <= old || maxSeen.CompareAndSwap(old, cur) {
						break
					}
				}
				defer current.Add(-1)

				select {
				case <-time.After(50 * time.Millisecond):
				case <-ctx.Done():
					return 0, ctx.Err()
				}

				return 0, nil
			})
		}
	}()

	// WithLimit makes Go block once the limit is reached, so
	// submissions must run in a separate goroutine. Wait may only be
	// called after all Go calls have completed.
	<-submitDone
	g.Wait()

	assert.Equal(t, int64(limit), maxSeen.Load(), "concurrency should be capped at the limit")
	assert.Equal(t, n, count, "all results should be delivered")
}

func TestWithLimitNonPositiveUnlimited(t *testing.T) {
	t.Parallel()

	for _, limit := range []int{0, -1} {
		t.Run("limit="+strconv.Itoa(limit), func(t *testing.T) {
			t.Parallel()

			// With no limit, Go must not block, so submissions
			// happen on this goroutine. All tasks rendezvous,
			// which is only possible if they truly run
			// concurrently.
			const n = 4

			var inside atomic.Int64
			release := make(chan struct{})

			count := 0
			g := gogroup.New(
				func(_ int, err error) bool {
					count++

					return true
				},
				gogroup.WithLimit(limit),
			)

			for range n {
				g.Go(func(ctx context.Context) (int, error) {
					if inside.Add(1) == n {
						close(release)
					}

					select {
					case <-release:
					case <-ctx.Done():
						return 0, ctx.Err()
					case <-time.After(2 * time.Second):
						return 0, assert.AnError
					}

					return 0, nil
				})
			}

			g.Wait()

			assert.Equal(t, n, count, "all tasks should have run concurrently and been delivered")
		})
	}
}

func TestWithLimitAlreadyCancelledDoesNotHang(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	count := 0
	g := gogroup.New(
		func(int, error) bool {
			count++

			return true
		},
		gogroup.WithContext(ctx),
		gogroup.WithLimit(2),
	)

	// add() must fail fast on the canceled context instead of
	// blocking for these submissions.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 5 {
			g.Go(func(context.Context) (int, error) { return 0, nil })
		}
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Go submissions blocked despite canceled context")
	}

	g.Wait()

	assert.Zero(t, count, "no result should be reported when context is already canceled")
}

func TestWithLimitBlockedSubmitUnblocksOnCancel(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	count := 0
	g := gogroup.New(
		func(int, error) bool {
			count++

			return true
		},
		gogroup.WithContext(ctx),
		gogroup.WithLimit(1),
	)

	// Occupy the single slot with a task that ignores ctx.
	slotTaken := make(chan struct{})
	unblock := make(chan struct{})
	ran := make(chan struct{}, 2)
	g.Go(func(context.Context) (int, error) {
		close(slotTaken)
		ran <- struct{}{}
		<-unblock

		return 0, nil
	})

	<-slotTaken

	// This submission blocks in add() waiting for a slot.
	submitDone := make(chan struct{})
	go func() {
		defer close(submitDone)
		g.Go(func(context.Context) (int, error) {
			ran <- struct{}{}

			return 0, nil
		})
	}()

	cancel()

	select {
	case <-submitDone:
	case <-time.After(2 * time.Second):
		t.Fatal("blocked Go did not return after context cancellation")
	}

	close(unblock)
	g.Wait()

	// The ctx-ignoring task may have its delivery discarded by the
	// cancellation; what matters is the blocked task never ran.
	assert.LessOrEqual(t, count, 1, "at most the first task's result should be delivered")
	assert.Len(t, ran, 1, "the blocked task should never have run")
}

func TestGoWaitWithCapacity(t *testing.T) {
	t.Parallel()

	tests := []struct {
		Name     string
		GoCount  int
		Capacity int
	}{
		{
			Name:     "equal",
			GoCount:  10,
			Capacity: 10,
		},
		{
			Name:     "small capacity",
			GoCount:  10,
			Capacity: 5,
		},
		{
			Name:     "large capacity",
			GoCount:  10,
			Capacity: 20,
		},
		{
			Name:     "zero",
			GoCount:  10,
			Capacity: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			var (
				got   = make(map[int]bool, tt.GoCount)
				count = 0
			)

			g := gogroup.New(func(val int, err error) bool {
				assert.NoError(t, err)
				got[val] = true
				count++

				return true
			}, gogroup.WithCapacity(tt.Capacity))

			for i := range tt.GoCount {
				g.Go(func(context.Context) (int, error) {
					return i, nil
				})
			}

			g.Wait()

			assert.Equal(t, tt.GoCount, count, "all results should be delivered")
			assert.Len(t, got, tt.GoCount, "all values should be unique")
			for i := range tt.GoCount {
				require.True(t, got[i], "value %d should have been delivered", i)
			}
		})
	}
}

// TestZeroValueGroupWorks verifies that the zero value of Group is
// ready to use: tasks run to completion and Wait returns, with
// results silently discarded (a nil callback accepts every result).
func TestZeroValueGroupWorks(t *testing.T) {
	t.Parallel()

	const n = 5

	var (
		g   gogroup.Group[int]
		ran atomic.Int64
	)

	for i := range n {
		g.Go(func(context.Context) (int, error) {
			ran.Add(1)

			return i, nil
		})
	}

	g.Wait()

	assert.Equal(t, int64(n), ran.Load(), "all tasks should have run")
}

// TestZeroValueGroupWaitWithoutTasks verifies that Wait on a zero-value
// group with no submitted tasks does not hang.
func TestZeroValueGroupWaitWithoutTasks(t *testing.T) {
	t.Parallel()

	var g gogroup.Group[int]

	done := make(chan struct{})
	go func() {
		defer close(done)
		g.Wait()
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Wait on a zero-value group without tasks did hang")
	}
}

// TestNewNilCallbackDiscardsResults verifies that New accepts a nil
// callback: every task runs, its result is silently discarded, and
// Wait returns without panicking.
func TestNewNilCallbackDiscardsResults(t *testing.T) {
	t.Parallel()

	const n = 5

	var ran atomic.Int64

	g := gogroup.New[int](nil)

	for i := range n {
		g.Go(func(context.Context) (int, error) {
			ran.Add(1)

			return i, nil
		})
	}

	g.Wait()

	assert.Equal(t, int64(n), ran.Load(), "all tasks should have run")
}

func BenchmarkGroup(b *testing.B) {
	for b.Loop() {
		group := gogroup.New(
			func(val int, err error) bool {
				return true
			},
		)

		for i := range 10 {
			group.Go(func(ctx context.Context) (int, error) {
				return i, nil
			})
		}

		group.Wait()
	}
}
