package goroutine_test

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestChallenge7(t *testing.T) {
	group := sync.WaitGroup{}
	ready := make(chan struct{})
	for range 100 {
		group.Add(1)
		group.Go(func() {
			defer group.Done()
			ready <- struct{}{}
			time.Sleep(3 * time.Second)
		})
	}

	for range 100 {
		<-ready
	}

	fmt.Println("Confirmed: All 100 goroutine has been activated!")

	totalCpu := runtime.NumCPU()
	fmt.Println("Total CPU:", totalCpu)

	totalThread := runtime.GOMAXPROCS(-1)
	fmt.Println("Total Thread:", totalThread)

	totalGoroutine := runtime.NumGoroutine()
	fmt.Println("Total Goroutine:", totalGoroutine)

	group.Wait()
}
