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
	group := gogroup.FirstErrorNoCallback()

	for iter := range maxIterations {
		group.Go(func(ctx context.Context) error {
			if iter == stopIteration {
				return fmt.Errorf("error at number %d", iter)
			}

			return nil
		})
	}

	if err := group.Wait(); err != nil {
		log.Println(err)
	}
}
