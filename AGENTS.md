# AGENTS.md

This file provides guidance for AI agents working with the `gogroup` repository.

## Project Overview

**gogroup** is a lightweight Go library for managing concurrent goroutines with structured error handling and context propagation. It provides a generic `group[T]` type that allows spawning multiple goroutines (`Go`) and collecting their results via a callback passed to `New`, with optional early termination and an optional concurrency limit. `Wait` blocks until all goroutines have finished and the callback has processed the last delivered result.

### Key Features

- **Generic type support** - Works with any result type `T`
- **Context propagation** - Each goroutine receives a derived context that is cancelled when the group is cancelled
- **Structured error handling** - Each result is delivered to the callback as a `(value, error)` pair
- **Early termination** - The callback passed to `New` can return `false` to stop receiving further results
- **Configurable parent context** - Via `WithContext` option
- **Optional concurrency limit** - Via `WithLimit` option; `Go` blocks until a slot frees up
- **Result channel capacity** - Via `WithCapacity` option; sets the buffer size of the result channel
- **FirstError/FirstErrorNoCallback** - Convenience wrappers for stopping at first error
- **Thread-safe** - Safe for concurrent `Go` calls from multiple goroutines

## Architecture

### Core Types

```go
// GoFn is the function signature for goroutines managed by the group
type GoFn[T any] func(ctx context.Context) (T, error)

// Result holds the result value and error from a goroutine
type Result[T any] struct {
    Value T
    Err   error
}

// CallbackFn receives the result of each completed task. Returning
// true keeps receiving results; returning false stops delivery,
// cancels the group context, and discards later results.
type CallbackFn[T any] func(val T, err error) bool

// group is the main type managing concurrent goroutines
type group[T any] struct {
    wg           sync.WaitGroup
    // resultChan carries results from Go goroutines to the collector.
    // It is closed by Wait once wg reaches zero.
    resultChan chan Result[T]

    // ctx is the context passed to every task. It is derived from
    // the group's parent context.
    ctx context.Context //nolint:containedctx

    // ctxCancelFn cancels ctx. It is called when the collector
    // returns, after the last delivered result (or early
    // termination); see collectResults.
    ctxCancelFn context.CancelFunc

    // limitChan holds one token per running task when a concurrency
    // limit is set. It is nil for unlimited concurrency.
    limitChan chan struct{}

    // collectDone is closed when collectResults returns: after the
    // callback has been invoked for the last delivered result (or has
    // requested early termination) and the group context is canceled.
    // Wait blocks on it so that it does not return before the callback
    // has processed the final result.
    collectDone chan struct{}

    // collectOnce ensures the collector goroutine is started at most
    // once, on the first Go or Wait call (see startCollector).
    collectOnce sync.Once

    // callback is the result handler passed to New. It is stored so
    // the collector goroutine can be started lazily.
    callback CallbackFn[T]
}

// CallbackValueNoReturnFn receives the value of a successfully
// completed task submitted to a *firstError[T] group via Go.
// Unlike the callback passed to New, it returns nothing: the value
// delivered to the callback cannot stop delivery or affect what
// Wait returns.
type CallbackValueNoReturnFn[T any] func(val T)

// GoErrorFn is a unit of work submitted to FirstErrorNoCallback. It
// receives a context and returns an error; any value produced by the
// task is discarded.
type GoErrorFn func(ctx context.Context) error

// firstError is the internal type behind FirstError[T].
type firstError[T any] struct {
    wg *group[T]
    // err holds the first error returned by any task. It is written
    // by the collector goroutine inside the callback passed to New
    // and is guaranteed to be visible only after Wait() returns.
    err error
}

// firstErrorNoCallback is the internal type behind FirstErrorNoCallback.
type firstErrorNoCallback struct {
    wg *group[struct{}]
    // err holds the first error returned by any task. It is written
    // by the collector goroutine inside the callback passed to New
    // and is guaranteed to be visible only after Wait() returns.
    err error
}
```

### Public API

#### `New[T any](callback CallbackFn[T], opts ...Option) *group[T]`
Creates a new group. A collector goroutine (`collectResults`) is started lazily on the first `Go` or `Wait` call (via `startCollector`/`sync.Once`, so merely constructing a group spawns nothing) and invokes `callback` with each result, in completion order, until `callback` returns `false`. Accepts optional `Option` functions.

#### `func (g *group[T]) Go(fn GoFn[T])`
Spawns a new goroutine running `fn`. The function receives a context derived from the group's parent context. If the context is already cancelled, the function is not invoked and no result is reported for it. With `WithLimit`, `Go` blocks until a concurrency slot frees up (see below); if the context is cancelled while blocked, the task is dropped without being invoked. `Go` is safe to call concurrently from multiple goroutines, provided all calls complete before `Wait` is called.

#### `func (g *group[T]) Wait()`
Blocks until all spawned goroutines have finished **and** the callback has processed the last delivered result: it waits for `wg`, closes `resultChan`, then blocks on `collectDone`, which `collectResults` closes on return (after invoking `ctxCancelFn`). It therefore never returns before the final callback invocation completes, so state written by the callback is safe to read afterwards. If the callback returned `false`, no further results are delivered and the group context is cancelled, but `Wait` still returns only once remaining goroutines have finished. Must be called exactly once, after all `Go` calls have completed.

#### `FirstError[T any](callback CallbackValueNoReturnFn[T], opts ...Option) *firstError[T]`
Creates a group that returns the first error returned by any of its tasks via `Wait`. For each task that completes successfully, `callback` is invoked with its value in completion order. If a task returns an error, delivery stops, the group context is cancelled, and `Wait` returns that error. If every task succeeds, `Wait` returns nil.

#### `FirstErrorNoCallback(opts ...Option) *firstErrorNoCallback`
Like `FirstError`, but without a per-task callback. Tasks produce only an error (values are discarded). `Wait` returns the first error, or nil if all succeed.

### Options

```go
type Option func(o *options)

func WithContext(ctx context.Context) Option
func WithLimit(limit int) Option
func WithCapacity(capacity int) Option
```

`WithContext` sets a parent context for the group. The group derives its own context from this parent.

`WithLimit` caps how many tasks may run concurrently: `Go` sends on `limitChan` (via `add`) before spawning and the task goroutine receives from it (via `done`) when it exits — i.e. a slot is held until the result has been handed to the collector. `add` selects on the group context: if it is cancelled while `Go` is blocked waiting for a slot, `add` returns `false` and the task is dropped without being invoked or reported. A non-positive limit means unlimited. **Caveat:** because the send in `add` blocks when the limit is reached, submitting more tasks than the limit from the same goroutine that will call `Wait` can deadlock if the running tasks cannot finish independently; submit from a separate goroutine in that case.

`WithCapacity` sets the buffer capacity of the result channel used to deliver results from task goroutines to the collector. A capacity of `0` (the default) creates an unbuffered channel: each task's result is sent only when the collector is ready to receive it. A positive capacity buffers up to that many results, allowing task goroutines to run ahead of a slow collector; a task goroutine blocks sending its result while the buffer is full, and the send unblocks when the collector receives a result or the group context is canceled. If `WithCapacity` is passed more than once, the last value wins.

## Usage Examples

See the `examples/` directory for runnable examples:
- `examples/group/` - Basic usage
- `examples/withcontext/` - Using parent context with timeout
- `examples/withlimit/` - Concurrency limit (submits from a separate goroutine)
- `examples/firsterror/` - First error returned by Wait
- `examples/firsterrornocallback/` - First error, no callback

### Basic Usage

```go
g := gogroup.New(func(val int, err error) bool {
    if err != nil {
        log.Printf("Error: %v", err)
        return true // continue processing
    }
    fmt.Printf("Result: %d\n", val)
    return true // continue processing; return false to stop early
})

for i := range 10 {
    g.Go(func(ctx context.Context) (int, error) {
        // Do work...
        return i, nil
    })
}

g.Wait()
```

### Early Termination

```go
// Stop after receiving value 2
g := gogroup.New(func(val int, err error) bool {
    fmt.Printf("Got: %d\n", val)
    return val != 2 // return false to stop consuming
})

for i := range 5 {
    g.Go(func(ctx context.Context) (int, error) {
        return i, nil
    })
}

g.Wait()
```

### With Concurrency Limit

```go
// At most 3 tasks run concurrently; Go blocks until a slot frees up.
g := gogroup.New(
    func(val int, err error) bool { return true },
    gogroup.WithLimit(3),
)

// Submit from a separate goroutine (or keep submissions <= limit):
// Go blocks when the limit is reached, so submitting more tasks than
// the limit from the goroutine that calls Wait can deadlock.
go func() {
    for i := range 10 {
        g.Go(func(ctx context.Context) (int, error) {
            return i, nil
        })
    }
}()

g.Wait()
```

### With Parent Context

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

g := gogroup.New(
    func(val int, err error) bool { return true },
    gogroup.WithContext(ctx),
)

g.Go(func(ctx context.Context) (int, error) {
    // This context will be cancelled if parent times out
    select {
    case <-time.After(10 * time.Second):
        return 0, errors.New("slow")
    case <-ctx.Done():
        return 0, ctx.Err()
    }
})

g.Wait()
```

#### FirstError — First error returned by Wait

```go
g := gogroup.FirstError(func(val int) {
    // callback receives values only for successful results
    fmt.Printf("Got: %d\n", val)
})

for i := range 5 {
    g.Go(func(ctx context.Context) (int, error) {
        return i, nil
    })
}

// Wait returns the first error, or nil if all succeed
if err := g.Wait(); err != nil {
    fmt.Println("First error:", err)
}
```

#### FirstErrorNoCallback — First error, no callback

```go
g := gogroup.FirstErrorNoCallback()

for i := range 5 {
    g.Go(func(ctx context.Context) error {
        return nil // or return error
    })
}

// Wait returns the first error, or nil if all succeed
if err := g.Wait(); err != nil {
    fmt.Println("First error:", err)
}
```

### Concurrent Go Calls

`Go` is safe to call concurrently from multiple goroutines:

```go
g := gogroup.New(func(val int, err error) bool { return true })
var wg sync.WaitGroup

for i := range 20 {
    wg.Add(1)
    go func() {
        defer wg.Done()
        g.Go(func(ctx context.Context) (int, error) { return i, nil })
    }()
}
wg.Wait()

g.Wait()
```

## Testing

Run tests with:

```bash
go test -v ./...
go test -race ./...  # with race detector
```

The test suite covers:
- Successful goroutine execution and result collection
- Error handling and propagation
- Early termination via the callback (passed to `New`) returning `false` (`TestWaitStopsOnFalse`)
- Already-cancelled context handling
- Context cancellation propagation to running goroutines
- Concurrent `Go` calls
- Concurrency limit enforcement via `WithLimit` (`TestWithLimitCapsConcurrency`), non-positive limit = unlimited (`TestWithLimitNonPositiveUnlimited`), and limit + cancelled context not hanging (`TestWithLimitAlreadyCancelledDoesNotHang`, `TestWithLimitBlockedSubmitUnblocksOnCancel`)
- Result channel capacity via `WithCapacity` (`TestGoWaitWithCapacity`)

## Development Guidelines

### Code Style
- Follow standard Go conventions (`gofmt`, `go vet`)
- Keep functions small and focused
- Use meaningful variable names
- Document exported types and functions

### Adding Features
1. Write tests first (TDD approach)
2. Ensure thread safety
3. Maintain backward compatibility
4. Update documentation

### Common Patterns

**Error handling in Go functions:**
```go
g.Go(func(ctx context.Context) (Result, error) {
    // Always respect context cancellation
    select {
    case <-ctx.Done():
        return Result{}, ctx.Err()
    default:
    }
    
    // Do work...
    return result, nil
})
```

**Resource cleanup with Wait:**
```go
// The callback is passed to New; Wait() takes no arguments.
g := gogroup.New(func(val T, err error) bool {
    // Process result
    if err != nil {
        // Handle error
    }
    // Return false to stop early, true to continue
    return true
})
g.Wait()
// Wait blocks until the callback has processed the last result;
// the group context is cancelled once the collector returns.
```

## Dependencies

- Go 1.27+ (as required by go.mod)
- `github.com/stretchr/testify` (test dependency only)

## Project Information

- **Path**: `/home/michael/programms/go/gogroup`
- **Module**: `github.com/Mikhalevich/gogroup`
- **Go version**: 1.27+
- **Dependencies**: `github.com/stretchr/testify v1.12.1`
- **License**: MIT

## License

MIT License - see LICENSE file.