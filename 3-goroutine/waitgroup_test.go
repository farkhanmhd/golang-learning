package goroutine_test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func RunAsynchronous(group *sync.WaitGroup) {
	defer group.Done()

	fmt.Println("Hello")
	time.Sleep(1 * time.Second)
}

func TestWaitGroup(t *testing.T) {
	group := &sync.WaitGroup{}

	for range 100 {
		group.Add(1)
		go RunAsynchronous(group)
	}

	group.Wait()
	fmt.Println("Finished")
}
