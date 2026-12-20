package gogroup

import (
	"context"
)

// options holds the configuration for a group under construction.
// Option functions mutate it, and New reads it once to create the
// group; it is not retained afterwards.
type options struct {
	// parentCtx is the context from which the group's context is
	// derived. It defaults to context.Background().
	parentCtx context.Context //nolint:containedctx

	// limit caps how many tasks may run concurrently. A non-positive
	// value means unlimited concurrency (the default).
	limit int

	// result channel capacity
	// 0 by default (non buffered channel).
	capacity int
}

// Option customizes a group at creation time.
//
// Options are passed to New and applied in order to the group's
// configuration before its context is created. See WithContext and
// WithLimit for the available options.
type Option func(o *options)

// WithContext returns an Option that sets the parent context of a
// group to ctx.
//
// The group derives its own context from ctx, so canceling ctx (or
// its deadline or timeout expiring) cancels the context passed to
// every task and prevents tasks that have not started yet from
// running. If WithContext is passed to New more than once, the last
// value wins.
//
// ctx must not be nil.
func WithContext(ctx context.Context) Option {
	return func(o *options) {
		o.parentCtx = ctx
	}
}

// WithLimit returns an Option that caps how many tasks may run
// concurrently.
//
// Once limit tasks are running, Go blocks until a running task
// finishes and frees a slot; a slot is released only after the task's
// result has been handed to the collector for the callback passed to
// New. Because Go blocks, limit must not be exceeded by submissions
// from the same goroutine that calls Wait unless the running tasks
// can finish independently; submit from a separate goroutine instead.
// Blocking stops if the group context is canceled, in which case the
// task is dropped without being invoked or reported.
//
// A non-positive limit means unlimited concurrency (the default). If
// WithLimit is passed to New more than once, the last value wins.
func WithLimit(limit int) Option {
	return func(o *options) {
		o.limit = limit
	}
}

// WithCapacity set result channel capacity value.
func WithCapacity(capacity int) Option {
	return func(o *options) {
		o.capacity = capacity
	}
}
