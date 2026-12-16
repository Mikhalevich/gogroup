package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Mikhalevich/gogroup"
)

const (
	maxIterations = 10
	stopIteration = 3
)

func main() {
	group := gogroup.FirstError(
		func(val int) {
			log.Println(val)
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

	if err := group.Wait(); err != nil {
		log.Println(err)
	}
}
