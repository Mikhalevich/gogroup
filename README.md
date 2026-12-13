# gogroup

A lightweight Go library for managing concurrent goroutines with structured error handling and context propagation. It provides a generic `group[T]` type that allows spawning multiple goroutines (`Go`) and collecting their results (`Wait`) with optional early termination.

## Features

- **Generic type support** — works with any result type `T`
- **Context propagation** — each goroutine receives a derived context that is cancelled when the group is cancelled
- **Structured error handling** — results are returned as `ErrPair[T]{Value, Err}` pairs
- **Early termination** — `Wait` callback can return `false` to stop consuming further results
- **Configurable parent context** — via `WithContext` option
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
    g := gogroup.New[int]()

    for i := 0; i < 10; i++ {
        i := i
        g.Go(func(ctx context.Context) (int, error) {
            return i, nil
        })
    }

    g.Wait(func(val int, err error) bool {
        if err != nil {
            fmt.Printf("error: %v\n", err)
            return true
        }
        fmt.Printf("result: %d\n", val)
        return true
    })
}
```

## API

### `New[T any](opts ...Option) *group[T]`

Creates a new group. Accepts optional `Option` functions.

### `func (g *group[T]) Go(fn GoFn[T])`

Spawns a new goroutine running `fn`. The function receives a context derived from the group's parent context. If the context is already cancelled, `fn` is not invoked.

```go
type GoFn[T any] func(ctx context.Context) (T, error)
```

### `func (g *group[T]) Wait(fn func(T, error) bool)`

Blocks until all spawned goroutines complete. For each result, calls `fn(value, err)`. If `fn` returns `false`, stops consuming further results (but all goroutines still run to completion). Cancels the group context after all goroutines finish.

### `ErrPair[T any]`

```go
type ErrPair[T any] struct {
    Value T
    Err   error
}
```

### Options

```go
type Option func(o *options)

func WithContext(ctx context.Context) Option
```

Sets a parent context for the group. The group derives its own context from this parent, so cancelling the parent cancels all running goroutines.

## Examples

- [`examples/group/main.go`](examples/group/main.go) — Basic usage
- [`examples/withcontext/main.go`](examples/withcontext/main.go) — Parent context with timeout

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
