package main

import (
	"fmt"

	"github.com/Mikhalevich/gogroup"
)

func main() {
	group := gogroup.New[int]()

	for i := range 10 {
		group.Go(func() (int, error) {
			return i, nil
		})
	}

	group.Wait(func(val int, err error) {
		fmt.Println(val, err)
	})
}
