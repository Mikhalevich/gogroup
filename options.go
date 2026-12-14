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

	limit int
}

// Option customizes a group at creation time.
//
// Options are passed to New and applied in order to the group's
// configuration before its context is created. See WithContext for
// the available option.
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

func WithLimit(limit int) Option {
	return func(o *options) {
		o.limit = limit
	}
}
