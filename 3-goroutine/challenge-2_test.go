package goroutine_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestChallenge2(t *testing.T) {
	var x int64 = 0
	group := sync.WaitGroup{}

	// Simulasi laporan muncul lebih cepat dari email yang
	// for range 1000 {
	// 	go func() {
	// 		time.Sleep(10 * time.Millisecond)
	// 		group.Add(1)
	// 		defer group.Done()

	// 		for range 100 {
	// 			atomic.AddInt64(&x, 1)
	// 		}
	// 	}()
	// }

	for range 1000 {
		group.Add(1)
		group.Go(func() {
			defer group.Done()
			for range 100 {
				atomic.AddInt64(&x, 1)
			}
		})
	}

	group.Wait()
	fmt.Println("Semua email terkirim! Total:", x)

	// Hanya untuk simulasi laporan muncul lebih cepat dari email yang sudah terkirim
	// time.Sleep(100 * time.Millisecond)
	// fmt.Println("Total riil  beberapa saat kemudian:", atomic.LoadInt64(&x))
}
