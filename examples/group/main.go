package main

import (
	"context"
	"fmt"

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
		fmt.Println(val, err)
		return true
	})
}
