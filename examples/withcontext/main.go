package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Mikhalevich/gogroup"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond*300)
	defer cancel()

	group := gogroup.New[int](gogroup.WithContext(ctx))

	for i := range 10 {
		group.Go(func(ctx context.Context) (int, error) {
			time.Sleep(time.Millisecond * time.Duration(i) * 100)
			return i, nil
		})
	}

	group.Wait(func(val int, err error) bool {
		fmt.Println(val, err)
		return true
	})
}
