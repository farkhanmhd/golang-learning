package goroutine_test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestPool(testing *testing.T) {
	pool := sync.Pool{
		// Overriding default value (nil to 'New')
		New: func() any {
			return "New"
		},
	}

	group := &sync.WaitGroup{}

	pool.Put("Farkhan")
	pool.Put("Mikel")
	pool.Put("Dapa")

	for range 10 {
		go func() {
			defer group.Done()
			group.Add(1)
			data := pool.Get()
			fmt.Println(data)
			time.Sleep(1 * time.Second)
			pool.Put(data)
		}()
	}

	group.Wait()
	fmt.Println("Finished")
}
