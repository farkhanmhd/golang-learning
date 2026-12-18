package context_practice_test

import (
	"context"
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"testing"
	"time"
)

func ProcessMonthlyReport(ctx context.Context) {
	fmt.Println("Memproses laporan...")
}

func TestContext1(t *testing.T) {
	// If on main(), use context.Background()
	ctx := context.TODO()
	ProcessMonthlyReport(ctx)
}

func TestContext1FromMain(t *testing.T) {
	ctx := context.Background()
	ProcessMonthlyReport(ctx)
}

type ContextKey string

const requestIdKey ContextKey = "requestId"

func HandleOrder(ctx context.Context) {
	ctx = context.WithValue(ctx, requestIdKey, "REQ-001")
	ValidateOrder(ctx)
}

func ValidateOrder(ctx context.Context) {
	fmt.Printf("[%s]: Validating Order...\n", ctx.Value(requestIdKey))
	SaveOrder(ctx)
}

func SaveOrder(ctx context.Context) {
	fmt.Printf("[%s] Order saved\n", ctx.Value(requestIdKey))
}

func TestContext2(t *testing.T) {
	ctx := context.TODO()
	HandleOrder(ctx)
}

func GenerateLiveSales(ctx context.Context, wg *sync.WaitGroup) chan int {
	channelSales := make(chan int)
	var (
		min = 1000
		max = 9999
	)
	wg.Add(1)
	wg.Go(func() {
		defer wg.Done()
		defer close(channelSales)

		for {
			rangeNum := rand.Intn(max-min+1) + min
			select {
			case <-ctx.Done():
				return
			case channelSales <- rangeNum:
				time.Sleep(1 * time.Second)
			}
		}
	})

	return channelSales
}

func TestContext3(t *testing.T) {
	fmt.Println("Total Goroutine:", runtime.NumGoroutine())
	wg := &sync.WaitGroup{}

	mainCtx := context.TODO()
	ctx, cancel := context.WithCancel(mainCtx)

	salesChannel := GenerateLiveSales(ctx, wg)
	fmt.Println("Total Goroutine:", runtime.NumGoroutine())

	counter := 0
	for s := range salesChannel {
		if counter == 5 {
			break
		}
		fmt.Println("Current Sales:", s)
		counter++
	}

	cancel()
	wg.Wait()
	fmt.Println("Total Goroutine:", runtime.NumGoroutine())
}

func GetDeliveryFee(ctx context.Context, wg *sync.WaitGroup, delay time.Duration) chan string {
	deliveryFeeChannel := make(chan string)
	wg.Add(1)
	wg.Go(func() {
		defer wg.Done()
		defer close(deliveryFeeChannel)

		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
			deliveryFeeChannel <- "Delivery Fee: IDR 15000"
		}
	})

	return deliveryFeeChannel
}

func TestContext4A(t *testing.T) {
	wg := &sync.WaitGroup{}
	mainCtx := context.TODO()
	ctx, cancel := context.WithTimeout(mainCtx, 3*time.Second)
	defer cancel()
	result := GetDeliveryFee(ctx, wg, 2*time.Second)
	deliveryFee, ok := <-result
	if !ok {
		fmt.Println("Error fetching Delivery Fee (Timeout)")
	} else {
		fmt.Println(deliveryFee)
	}
	wg.Wait()
}

func TestContext4B(t *testing.T) {
	wg := &sync.WaitGroup{}
	mainCtx := context.TODO()
	ctx, cancel := context.WithTimeout(mainCtx, 3*time.Second)
	defer cancel()
	result := GetDeliveryFee(ctx, wg, 5*time.Second)
	deliveryFee, ok := <-result
	if !ok {
		fmt.Println("Error fetching Delivery Fee (Timeout)")
	} else {
		fmt.Println(deliveryFee)
	}
	wg.Wait()
}

func ExportTransaction(ctx context.Context, wg *sync.WaitGroup) chan string {
	channel := make(chan string)
	wg.Add(1)
	counter := 1
	wg.Go(func() {
		defer wg.Done()
		defer close(channel)

		for {
			select {
			case <-ctx.Done():
				return
			default:
				channel <- fmt.Sprintf("Exported Transaction: %d", counter)
				counter++
				time.Sleep(1 * time.Second)
			}
		}

	})

	return channel
}

func TestContext5(t *testing.T) {
	wg := &sync.WaitGroup{}
	mainCtx := context.TODO()
	ctx, cancel := context.WithDeadline(mainCtx, time.Now().Add(3*time.Second))
	defer cancel()
	transactions := ExportTransaction(ctx, wg)

	for t := range transactions {
		fmt.Println(t)
	}

	wg.Wait()
}
