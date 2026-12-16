package gogroup_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/Mikhalevich/gogroup"
)

func BenchmarkFirstError(b *testing.B) {
	for b.Loop() {
		const (
			maxIterations = 10
			stopIteration = 3
		)

		group := gogroup.FirstError(
			func(val int) {
			},
		)

		for iter := range maxIterations {
			group.Go(func(ctx context.Context) (int, error) {
				if iter == stopIteration {
					return 0, fmt.Errorf("error at number %d", iter)
				}

				return iter, nil
			})
		}

		//nolint:staticcheck
		if err := group.Wait(); err != nil {
		}
	}
}
