# gogroup

A lightweight Go library for managing concurrent goroutines with structured error handling and context propagation. It provides a generic `group[T]` type that allows spawning multiple goroutines (`Go`) and collecting their results via a callback passed to `New`, with optional early termination and an optional concurrency limit. Call `Wait` to block until all goroutines have finished and the callback has processed the last delivered result.

## Features

- **Generic type support** — works with any result type `T`
- **Context propagation** — each goroutine receives a derived context that is cancelled when the group is cancelled
- **Structured error handling** — each result is delivered to the callback as a `(value, error)` pair
- **Early termination** — the callback passed to `New` can return `false` to stop receiving further results
- **Configurable parent context** — via `WithContext` option
- **Optional concurrency limit** — via `WithLimit` option; `Go` blocks until a slot frees up
- **Result channel capacity** — via `WithCapacity` option; sets the buffer size of the result channel
- **Thread-safe** — safe for concurrent `Go` calls from multiple goroutines

## Installation

```bash
go get github.com/Mikhalevich/gogroup
```

Requires **Go 1.27+**.

## Quick Start

```go
package main

import (
    "context"
    "fmt"

    "github.com/Mikhalevich/gogroup"
)

func main() {
    g := gogroup.New(func(val int, err error) bool {
        if err != nil {
            fmt.Printf("error: %v\n", err)
            return true
        }
        fmt.Printf("result: %d\n", val)
        return true // keep receiving results; return false to stop early
    })

    for i := range 10 {
        g.Go(func(ctx context.Context) (int, error) {
            return i, nil
        })
    }

    g.Wait()
}
```

## API

### `New[T any](callback CallbackFn[T], opts ...Option) *group[T]`

Creates a new group. A collector goroutine is started on the first `Go` or `Wait` call and invokes `callback` with each result, in completion order, until `callback` returns `false`. Accepts optional `Option` functions to customize the group (see [Options](#options)).

```go
type CallbackFn[T any] func(val T, err error) bool
```

The callback runs in the collector goroutine, not in the goroutine that calls `Wait`. It must return `true` to keep receiving results. Returning `false` stops delivery, cancels the group context, and discards any results that arrive afterwards.

### `func (g *group[T]) Go(fn GoFn[T])`

Spawns a new goroutine running `fn`. The function receives a context derived from the group's parent context. If the context is already cancelled, `fn` is not invoked and no result is reported for it. With a concurrency limit (see `WithLimit`), `Go` blocks until a slot frees up; if the context is cancelled while blocked, the task is dropped. `Go` is safe to call concurrently from multiple goroutines, provided all calls complete before `Wait` is called.

```go
type GoFn[T any] func(ctx context.Context) (T, error)
```

### `func (g *group[T]) Wait()`

Blocks until all spawned goroutines have finished **and** the callback has processed the last delivered result — it never returns before the final callback invocation completes, so any state written by the callback is safe to read afterwards. If the callback returned `false`, the group context has been cancelled and remaining results are discarded, but `Wait` still returns only once any remaining goroutines have finished. `Wait` must be called exactly once, after all `Go` calls have completed.

### `Result[T any]`

```go
type Result[T any] struct {
    Value T
    Err   error
}
```

### Options

```go
type Option func(o *options)

func WithContext(ctx context.Context) Option
func WithLimit(limit int) Option
func WithCapacity(capacity int) Option
```

**`WithContext`** sets a parent context for the group. The group derives its own context from this parent, so cancelling the parent cancels all running goroutines and prevents tasks that have not started yet from running.

**`WithLimit`** caps how many tasks may run concurrently. Once the limit is reached, `Go` blocks until a running task finishes and frees a slot (the slot is released only after its result has been handed to the collector). If the group context is cancelled while `Go` is blocked, submission stops and the task is dropped. A non-positive limit means unlimited concurrency. Because `Go` blocks, do not submit more tasks than the limit from the same goroutine that will call `Wait` unless running tasks can finish independently — submit from a separate goroutine instead.

**`WithCapacity`** sets the buffer capacity of the result channel used to deliver results from task goroutines to the collector. A capacity of `0` (the default) creates an unbuffered channel: each task's result is sent only when the collector is ready to receive it. A positive capacity buffers up to that many results, allowing task goroutines to run ahead of a slow collector; a task goroutine blocks sending its result while the buffer is full, and the send unblocks when the collector receives a result or the group context is canceled. If `WithCapacity` is passed more than once, the last value wins.

### `FirstError[T any](callback CallbackValueNoReturnFn[T], opts ...Option) *firstError[T]`

Creates a group that returns the first error from any task via `Wait`. For each task that completes successfully, `callback` is invoked with its value in completion order. If a task returns an error, delivery stops, the group context is cancelled, and `Wait` returns that error.

```go
type CallbackValueNoReturnFn[T any] func(val T)
```

The callback may be `nil` if successful values don't need to be processed.

```go
g := gogroup.FirstError(func(val int) {
    fmt.Printf("Got: %d\n", val)
})

for i := range 5 {
    g.Go(func(ctx context.Context) (int, error) {
        return i, nil // or return an error
    })
}

// Wait returns the first error, or nil if all succeed
if err := g.Wait(); err != nil {
    fmt.Println("First error:", err)
}
```

### `FirstErrorNoCallback(opts ...Option) *firstErrorNoCallback`

Like `FirstError`, but without a per-task callback. Tasks produce only an error (values are discarded):

```go
type GoErrorFn func(ctx context.Context) error
```

```go
g := gogroup.FirstErrorNoCallback()

for i := range 5 {
    g.Go(func(ctx context.Context) error {
        return nil // or return an error
    })
}

// Wait returns the first error, or nil if all succeed
if err := g.Wait(); err != nil {
    fmt.Println("First error:", err)
}
```

## Concurrent Go Calls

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

## Examples

- [`examples/group/main.go`](examples/group/main.go) — Basic usage
- [`examples/withcontext/main.go`](examples/withcontext/main.go) — Parent context with timeout
- [`examples/withlimit/main.go`](examples/withlimit/main.go) — Concurrency limit
- [`examples/firsterror/main.go`](examples/firsterror/main.go) — First error returned by Wait
- [`examples/firsterrornocallback/main.go`](examples/firsterrornocallback/main.go) — First error, no callback

## Testing

```bash
go test -v ./...
go test -race ./...  # with race detector
```

## Project Information

- **Path**: `/home/michael/programms/go/gogroup`
- **Module**: `github.com/Mikhalevich/gogroup`
- **Go version**: 1.27+
- **Dependencies**: `github.com/stretchr/testify v1.12.1`
- **License**: MIT
