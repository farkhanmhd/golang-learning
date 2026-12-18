package goroutine_test

import (
	"fmt"
	"testing"
	"time"
)

func TransferEwallet(from, to *UserBalance, amount int) {
	first, second := from, to
	if from.Name > to.Name {
		first, second = to, from
	}

	first.Lock()
	second.Lock()
	defer second.Unlock()
	defer first.Lock()

	from.Change(-amount)
	to.Change(amount)
}

func TestChallenge3(t *testing.T) {
	user1 := UserBalance{Name: "Farkhan", Balance: 1000000}
	user2 := UserBalance{Name: "Mikel", Balance: 1000000}

	go TransferEwallet(&user1, &user2, 100000) // Farkhan -> Mikel
	go TransferEwallet(&user2, &user1, 200000) // Mikel -> Farkhan

	time.Sleep(1 * time.Second)
	fmt.Println(user1.Balance)
	fmt.Println(user2.Balance)
}
