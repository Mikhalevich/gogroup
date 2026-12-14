package gogroup

import (
	"context"
)

type options struct {
	parentCtx context.Context //nolint:containedctx
}

type Option func(o *options)

func WithContext(ctx context.Context) Option {
	return func(o *options) {
		o.parentCtx = ctx
	}
}
