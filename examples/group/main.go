package main

import (
	"context"
	"log"

	"github.com/Mikhalevich/gogroup"
)

func main() {
	group := gogroup.New[int]()

	for i := range 10 {
		group.Go(func(ctx context.Context) (int, error) {
			return i, nil
		})
	}

	group.Wait(func(val int, err error) bool {
		log.Println(val, err)

		return true
	})
}
