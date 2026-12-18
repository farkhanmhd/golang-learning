package goroutine_test

import (
	"fmt"
	"testing"
	"time"
)

func TestChallenge5(t *testing.T) {
	channel1 := make(chan string)
	channel2 := make(chan string)
	defer close(channel1)
	defer close(channel2)

	go GiveMeResponse(channel1)
	go GiveMeResponse(channel2)
	counter := 0
	for {
		select {
		case data := <-channel1:
			fmt.Println("Data from channel1", data)
			counter++
		case data := <-channel2:
			fmt.Println("Data from channel2", data)
			counter++

		// Could just delete this to prevent high cpu usage
		default:
			fmt.Println("Waiting for data...")
			time.Sleep(1 * time.Second)
		}

		if counter == 2 {
			break
		}
	}

}
