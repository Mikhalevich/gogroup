# AGENTS.md

This file provides guidance for AI agents working with the `gogroup` repository.

## Project Overview

**gogroup** is a lightweight Go library for managing concurrent goroutines with structured error handling and context propagation. It provides a generic `group[T]` type that allows spawning multiple goroutines (`Go`) and collecting their results (`Wait`) with optional early termination.

### Key Features

- **Generic type support** - Works with any result type `T`
- **Context propagation** - Each goroutine receives a derived context that is cancelled when the group is cancelled
- **Structured error handling** - Results are returned as `ErrPair[T]{Value, Err}` pairs
- **Early termination** - `Wait` callback can return `false` to stop consuming further results
- **Configurable parent context** - Via `WithContext` option
- **Thread-safe** - Safe for concurrent `Go` calls from multiple goroutines

## Architecture

### Core Types

```go
// GoFn is the function signature for goroutines managed by the group
type GoFn[T any] func(ctx context.Context) (T, error)

// ErrPair holds the result value and error from a goroutine
type ErrPair[T any] struct {
    Value T
    Err   error
}

// group is the main type managing concurrent goroutines
type group[T any] struct {
    wg           sync.WaitGroup
    errPairChan  chan ErrPair[T]
    ctx          context.Context
    ctxCancelFn  context.CancelFunc
}
```

### Public API

#### `New[T any](opts ...Option) *group[T]`
Creates a new group. Accepts optional `Option` functions.

#### `func (g *group[T]) Go(fn GoFn[T])`
Spawns a new goroutine running `fn`. The function receives a context derived from the group's parent context. If the context is already cancelled, the function is not invoked.

#### `func (g *group[T]) Wait(fn func(T, error) bool)`
Blocks until all spawned goroutines complete. For each result, calls `fn(value, err)`. If `fn` returns `false`, stops consuming further results (but all goroutines still run to completion). Cancels the group context after all goroutines finish.

### Options

```go
type Option func(o *options)

func WithContext(ctx context.Context) Option
```
Sets a parent context for the group. The group derives its own context from this parent.

## Usage Examples

See the `examples/` directory for runnable examples:
- `examples/group/` - Basic usage
- `examples/withcontext/` - Using parent context with timeout

### Basic Usage

```go
g := gogroup.New[int]()

for i := 0; i < 10; i++ {
    i := i
    g.Go(func(ctx context.Context) (int, error) {
        // Do work...
        return i, nil
    })
}

g.Wait(func(val int, err error) bool {
    if err != nil {
        log.Printf("Error: %v", err)
        return true // continue processing
    }
    fmt.Printf("Result: %d\n", val)
    return true // continue processing
})
```

### Early Termination

```go
g := gogroup.New[int]()

for i := 0; i < 5; i++ {
    i := i
    g.Go(func(ctx context.Context) (int, error) {
        return i, nil
    })
}

// Stop after receiving value 2
g.Wait(func(val int, err error) bool {
    fmt.Printf("Got: %d\n", val)
    return val != 2 // return false to stop consuming
})
```

### With Parent Context

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

g := gogroup.New[int](gogroup.WithContext(ctx))

g.Go(func(ctx context.Context) (int, error) {
    // This context will be cancelled if parent times out
    select {
    case <-time.After(10 * time.Second):
        return 0, errors.New("slow")
    case <-ctx.Done():
        return 0, ctx.Err()
    }
})

g.Wait(func(val int, err error) bool { return true })
```

### Concurrent Go Calls

`Go` is safe to call concurrently from multiple goroutines:

```go
g := gogroup.New[int]()
var wg sync.WaitGroup

for i := 0; i < 20; i++ {
    i := i
    wg.Add(1)
    go func() {
        defer wg.Done()
        g.Go(func(ctx context.Context) (int, error) { return i, nil })
    }()
}
wg.Wait()

g.Wait(func(val int, err error) bool { return true })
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
- Early termination via `Wait` callback returning `false`
- Already-cancelled context handling
- Context cancellation propagation to running goroutines
- Concurrent `Go` calls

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
g.Wait(func(val T, err error) bool {
    // Process result
    if err != nil {
        // Handle error
    }
    // Return false to stop early, true to continue
    return true
})
// Context is automatically cancelled after Wait returns
```

## Dependencies

- Go 1.27+ (as required by go.mod)
- `github.com/stretchr/testify` (test dependency only)

## License

MIT License - see LICENSE file.