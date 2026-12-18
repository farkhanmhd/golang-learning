package goroutine_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestChallenge1A(t *testing.T) {
	wg := sync.WaitGroup{}
	mutex := sync.Mutex{}
	x := 0
	for range 1000 {
		go func() {
			defer wg.Done()
			wg.Add(1)
			for range 100 {
				mutex.Lock()
				x++
				mutex.Unlock()
			}
		}()
	}

	wg.Wait()
	fmt.Println("Counter = ", x)
}

func TestChallenge1B(t *testing.T) {
	wg := sync.WaitGroup{}
	var x int64 = 0
	for range 1000 {
		wg.Add(1)
		wg.Go(func() {
			defer wg.Done()
			for range 100 {
				atomic.AddInt64(&x, 1)
			}
		})
	}

	wg.Wait()
	fmt.Println("Counter = ", x)
}
