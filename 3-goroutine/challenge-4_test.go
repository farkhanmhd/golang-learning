package goroutine_test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

var (
	c4Locker = &sync.Mutex{}
	c4Cond   = sync.NewCond(c4Locker)
	c4Group  = sync.WaitGroup{}
	orderQty = 0
)

func WaitWorker(workerID int) {
	defer c4Group.Done()
	c4Cond.L.Lock()
	defer c4Cond.L.Unlock()

	for orderQty == 0 {
		fmt.Printf("Worker %d: Belum ada pesanan, kembali tidur...\n", workerID)
		c4Cond.Wait()
	}
	orderQty--
	fmt.Printf("Worker %d: Berhasil memproses 1 pesanan! Sisa pesanan: %d\n", workerID, orderQty)
}

func TestChallenge4(t *testing.T) {
	for i := range 3 {
		c4Group.Add(1)
		go WaitWorker(i)
	}

	time.Sleep(1 * time.Second)
	c4Cond.L.Lock()
	orderQty = 2
	fmt.Println("\n[Sistem] 2 pesanan baru masuk! Membangunkan semua worker...")
	c4Cond.Broadcast()
	c4Cond.L.Unlock()

	time.Sleep(1 * time.Second)
	c4Cond.L.Lock()
	orderQty = 1
	fmt.Println("\n[Sistem] 1 pesanan tambahan masuk...")
	c4Cond.Signal()
	c4Cond.L.Unlock()

	c4Group.Wait()
	fmt.Println("\nSemua pesanan selesai diproses")
}
