package goroutine_test

import (
	"fmt"
	"testing"
	"time"
)

func TestTick(t *testing.T) {
	channel := time.Tick(1 * time.Second)

	for time := range channel {
		fmt.Println(time)
	}
}
