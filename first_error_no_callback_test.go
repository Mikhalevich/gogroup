package gogroup_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/Mikhalevich/gogroup"
)

func BenchmarkFirstErrorNoCallback(b *testing.B) {
	for b.Loop() {
		const (
			maxIterations = 10
			stopIteration = 3
		)

		group := gogroup.FirstErrorNoCallback()

		for iter := range maxIterations {
			group.Go(func(ctx context.Context) error {
				if iter == stopIteration {
					return fmt.Errorf("error at number %d", iter)
				}

				return nil
			})
		}

		//nolint:staticcheck
		if err := group.Wait(); err != nil {
		}
	}
}
