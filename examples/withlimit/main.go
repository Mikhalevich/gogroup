package main

import (
	"context"
	"log"
	"time"

	"github.com/Mikhalevich/gogroup"
)

const (
	limit    = 3
	nTasks   = 10
	taskTime = 200 * time.Millisecond
)

func main() {
	group := gogroup.New(
		func(val int, err error) bool {
			if err != nil {
				log.Printf("error: %v", err)

				return true
			}
			log.Printf("result: %d", val)

			return true
		},
		gogroup.WithLimit(limit),
	)

	for i := range nTasks {
		group.Go(func(ctx context.Context) (int, error) {
			select {
			case <-time.After(taskTime):
				return i, nil
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		})
	}

	group.Wait()
}
