package main

import (
	"context"
	"fmt"
	"time"
)

func main() {

	newCont, toCancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer toCancel()

	fmt.Println(slowlySpell(newCont, "meridian"))

}

func slowlySpell(ctx context.Context, word string) error {

	for _, letter := range word {

		select {

		case <-ctx.Done():
			return ctx.Err()

		default:
			fmt.Println(string(letter))
			time.Sleep(1 * time.Second)

		}

	}

	return nil

}
