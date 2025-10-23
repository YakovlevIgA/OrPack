package example_test

import (
	"fmt"
	"time"

	"firstIne/or"
)

func sig(after time.Duration) <-chan interface{} {
	c := make(chan interface{})
	go func() {
		defer close(c)
		time.Sleep(after)
	}()
	return c
}

func ExampleOr() {
	start := time.Now()

	<-or.Or(
		sig(2*time.Hour),
		sig(1*time.Second),
		sig(5*time.Second),
	)

	fmt.Println("done after:", time.Since(start).Round(time.Second))
	
}
