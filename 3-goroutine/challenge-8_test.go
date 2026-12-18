package goroutine_test

import (
	"fmt"
	"sync"
	"testing"
)

func TestChallenge8(t *testing.T) {
	wg := &sync.WaitGroup{}
	for i := range 100000 {
		wg.Add(1)
		wg.Go(func() {
			defer wg.Done()
			fmt.Println("Display", i)
		})
	}

	wg.Wait()
}
