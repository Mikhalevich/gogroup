package main

import (
	"context"
	"log"
	"time"

	"github.com/Mikhalevich/gogroup"
)

const (
	timeout            = 300 * time.Millisecond
	baseSleepIncrement = 100 * time.Millisecond
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	group := gogroup.New(
		func(val int, err error) bool {
			log.Println(val, err)

			return true
		},
		gogroup.WithContext(ctx),
	)

	for i := range 10 {
		group.Go(func(ctx context.Context) (int, error) {
			time.Sleep(time.Duration(i) * baseSleepIncrement)

			return i, nil
		})
	}

	group.Wait()
}
