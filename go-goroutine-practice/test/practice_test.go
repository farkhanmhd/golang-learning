package test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"golang.org/x/sync/errgroup"
)

func sendEmail(id int) {
	fmt.Printf("Sending email to customer #%d\n", id)
	time.Sleep(2 * time.Second)
	fmt.Printf("Email sent to customer #%d\n", id)
}

func TestPracticeOne(t *testing.T) {
	sendEmail(1)
	sendEmail(2)
	sendEmail(3)

	time.Sleep(1 * time.Second)

	fmt.Println("All emails sent")
}

func sendEmail2(wg *sync.WaitGroup, id int) {
	defer wg.Done()
	fmt.Printf("Sending email to customer #%d\n", id)
	time.Sleep(2 * time.Second)
	fmt.Printf("Email sent to customer #%d\n", id)
}

func TestPracticeTwo(t *testing.T) {
	var wg sync.WaitGroup

	wg.Add(3)
	go sendEmail2(&wg, 1)
	go sendEmail2(&wg, 2)
	go sendEmail2(&wg, 3)

	wg.Wait()

	fmt.Println("All emails sent")
}

func TestChannel(t *testing.T) {
	messages := make(chan string)

	go func() {
		messages <- "Email selesai dikirim"
	}()

	message := <-messages
	fmt.Println(message)
}

func TestChannel2(t *testing.T) {
	ch := make(chan int)

	ch <- 10
	fmt.Println("Done")
}

func TestChannel3(t *testing.T) {
	ch := make(chan int, 2)
	ch <- 10

	// Deadlock
	ch <- 20
	ch <- 30
	fmt.Println("Done")
}

func TestTimeout(t *testing.T) {
	resultCh := make(chan string)
	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)

	defer cancel()

	go func() {
		time.Sleep(3 * time.Second)
		resultCh <- "A message arrived"
	}()

	select {
	case <-resultCh:
		fmt.Println("Received result")
	case <-ctx.Done():
		fmt.Println("Process cancelled or Deadlock")
	}
}

func TestRaceCondition(t *testing.T) {
	var stock int
	var wg sync.WaitGroup

	for range 1000 {
		wg.Add(1)

		wg.Go(func() {
			defer wg.Done()
			stock++
		})
	}

	wg.Wait()
	fmt.Println("Stock:", stock)
}

func TestMutex(t *testing.T) {
	var stock int
	var wg sync.WaitGroup
	var mu sync.Mutex

	for range 1000 {
		wg.Add(1)

		wg.Go(func() {
			defer wg.Done()
			mu.Lock()
			stock++
			mu.Unlock()
		})
	}

	wg.Wait()
	fmt.Println("Stock:", stock)
}

func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(200 * time.Millisecond)
	}
}

func TestWorker(t *testing.T) {
	jobs := make(chan int)
	var wg sync.WaitGroup

	for id := range 3 {
		wg.Add(1)
		go worker(id, jobs, &wg)
	}

	for job := range 8 {
		jobs <- job
	}
	close(jobs)

	wg.Wait()
	fmt.Println("All jobs finished")
}

func check(id int) int {
	time.Sleep(100 * time.Millisecond)
	return id * 10
}

func TestFanInOut(t *testing.T) {
	jobs := make(chan int)
	results := make(chan int)

	var wg sync.WaitGroup

	// Fan-out: some goroutines doing jobs
	for range 3 {
		wg.Go(func() {
			for id := range jobs {
				results <- check(id)
			}
		})
	}

	// Fan-in: 1 goroutine closing results after all jobs done
	go func() {
		wg.Wait()
		close(results)
	}()

	// Send Jobs
	go func() {
		defer close(jobs)

		for id := range 6 {
			jobs <- id
		}
	}()

	// Collect result from all workers
	for result := range results {
		fmt.Println("Result", result)
	}
}

func generate(orders ...int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for _, order := range orders {
			out <- order
		}
	}()

	return out
}

func double(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for value := range in {
			out <- value * 2
		}
	}()

	return out
}

func TestPipeline(t *testing.T) {
	orders := generate(100, 150, 200)
	totals := double(orders)

	for total := range totals {
		fmt.Println(total)
	}
}

func worker2(ch chan int) {
	value := <-ch
	fmt.Println("Menerima", value)
}

func TestLeak(t *testing.T) {
	ch := make(chan int)
	go worker2(ch)
	fmt.Println("Program finished")
}

func worker3(ctx context.Context) {
	select {
	case <-time.After(5 * time.Second):
		fmt.Println("Task finished")
	case <-ctx.Done():
		fmt.Println("Task cancelled", ctx.Err())
	}
}

func TestCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	go worker3(ctx)
	time.Sleep(200 * time.Millisecond)
	cancel()
	time.Sleep(100 * time.Millisecond)
}

func TestErrorGroup(t *testing.T) {
	group, ctx := errgroup.WithContext(context.Background())

	tasks := []string{"customer", "payment", "delivery"}

	for _, task := range tasks {
		task := task

		group.Go(func() error {
			duration := time.Second

			if task == "payment" {
				duration = 100 * time.Millisecond
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(duration):
				if task == "payment" {
					return fmt.Errorf("Failed processing payment %s", task)
				}

				fmt.Println("Finished", task)
				return nil
			}
		})
	}

	if err := group.Wait(); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("All process finished")

}

func TestIntroGoroutine(t *testing.T) {
	fmt.Println("Starting order process...")
	time.Sleep(2 * time.Second)
	fmt.Println("Order completed")
}

func sendEmail3() {
	time.Sleep(2 * time.Second)
	fmt.Println("Email sent!")
}

func TestSendEmail(t *testing.T) {
	fmt.Println("Start")
	sendEmail3()
	fmt.Println("Done")
}

func TestSendEmailWithGo(t *testing.T) {
	fmt.Println("Start")
	go sendEmail3() // not waiting. go next line
	fmt.Println("Done")
}

func sendEmail4(wg *sync.WaitGroup, id int) {
	defer wg.Done()

	fmt.Printf("Starting to send email to customer %d\n", id)
	time.Sleep(2 * time.Second)
	fmt.Printf("Email sent to customer %d\n", id)
}

func TestWaitGroup2(t *testing.T) {
	var wg sync.WaitGroup

	for i := range 3 {
		wg.Add(1)
		go sendEmail4(&wg, i)
	}

	wg.Wait()
	fmt.Println("All mail sent")
}

func TestChannel4(t *testing.T) {
	ch := make(chan int)

	go func() {
		fmt.Println("Sending number...")
		ch <- 42
		fmt.Println("Number sent!")
	}()

	number := <-ch
	fmt.Println("Number received", number)
}

func TestBufferredChannel(t *testing.T) {
	ch := make(chan int, 2)

	ch <- 10
	ch <- 20

	fmt.Println(<-ch)
	fmt.Println(<-ch)
}

func sendNumbers(ch chan<- int) {
	defer close(ch)
	for i := range 3 {
		ch <- i
	}
}

func receiveNumbers(ch <-chan int) {
	for number := range ch {
		fmt.Println("Receiving:", number)
	}
}

func TestDirectionalChannel(t *testing.T) {
	ch := make(chan int)
	go sendNumbers(ch)
	receiveNumbers(ch)

	fmt.Println("All numbers received")
}

func TestSelectChannel(t *testing.T) {
	chA := make(chan string)
	chB := make(chan string)

	go func() {
		chA <- "Result from A"
	}()

	go func() {
		chB <- "Result from B"
	}()

	select {
	case result := <-chA:
		fmt.Println(result)
	case result := <-chB:
		fmt.Println(result)
	default:
		fmt.Println("No data yet")
	}
}

func TestSelectTimeout(t *testing.T) {
	resultCh := make(chan string)

	go func() {
		time.Sleep(2 * time.Second)
		resultCh <- "API Finished"
	}()

	select {
	case result := <-resultCh:
		fmt.Println(result)
	case <-time.After(1 * time.Second):
		fmt.Println("Timeout: API Took too long")
	}
}

func doWork(ctx context.Context) {
	select {
	case <-time.After(3 * time.Second):
		fmt.Println("Task finished")
	case <-ctx.Done():
		fmt.Println("Task Cancelled", ctx.Err())

	}
}

func TestSelectTimeoutWithContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	doWork(ctx)
}

func TestRaceCondition2(t *testing.T) {
	var (
		counter int
		wg      sync.WaitGroup
	)

	for range 1000 {
		wg.Go(func() {
			counter++
		})
	}

	wg.Wait()
	fmt.Println("Counter:", counter)
}

func TestRaceCondition3(t *testing.T) {
	var (
		counter int
		wg      sync.WaitGroup
		mu      sync.Mutex
	)

	for range 1000 {
		wg.Go(func() {
			mu.Lock()
			defer mu.Unlock()
			counter++
		})
	}

	wg.Wait()
	fmt.Println("Counter:", counter)
}

type ProductStore struct {
	mu     sync.RWMutex
	prices map[string]int
}

func (s *ProductStore) GetPrice(name string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.prices[name]
}

func (s *ProductStore) SetPrice(name string, price int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prices[name] = price
}

func TestRWMutex(t *testing.T) {
	var wg sync.WaitGroup
	store := ProductStore{
		prices: map[string]int{
			"Coffee": 15000,
			"Tea":    10000,
		},
	}

	// some goroutine read prices
	for range 3 {
		wg.Go(func() {
			fmt.Println("Coffee:", store.GetPrice("Coffee"))
		})
	}

	// other goroutine updating the price
	wg.Go(func() {
		store.SetPrice("Coffee", 18000)
		fmt.Println("Price updated")
	})

	wg.Wait()
}

func worker4(id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		fmt.Printf("Worker %d processing order %d\n", id, job)
		time.Sleep(200 * time.Millisecond)
	}
}

func TestWorkerPool(t *testing.T) {
	const workerCount = 3
	const jobCount = 10

	jobs := make(chan int)
	var wg sync.WaitGroup

	// run 3 worker
	for i := range workerCount {
		wg.Add(1)
		go worker4(i, jobs, &wg)
	}

	// send 10 jobs to queue
	for job := 1; job <= jobCount; job++ {
		jobs <- job
	}

	// tell workers that there is no more job(s)
	close(jobs)

	// wait all workers
	wg.Wait()
	fmt.Println("All orders have been processed")
}

func worker5(ch <-chan int) {
	for value := range ch {
		fmt.Println(value)
	}

	fmt.Println("Worker finished")
}

func TestGoroutineLeak(t *testing.T) {
	ch := make(chan int)
	go worker5(ch)
	fmt.Println("Program finished")
}

func worker6(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker stopped:", ctx.Err())
			return
		case <-time.After(500 * time.Millisecond):
			fmt.Println("Worker finished working")
		}
	}
}

func TestWorkerWithContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		1600*time.Millisecond,
	)
	defer cancel()
	worker6(ctx)
	fmt.Println("Program finished")
}

func TestErrorGroup2(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		select {
		case <-time.After(500 * time.Millisecond):
			fmt.Println("API A Success")
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	group.Go(func() error {
		select {
		case <-time.After(200 * time.Millisecond):
			fmt.Println("API B Failed")
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	group.Go(func() error {
		select {
		case <-time.After(1 * time.Second):
			fmt.Println("API C Success")
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	if err := group.Wait(); err != nil {
		fmt.Println("Operation failed:", err)
		return
	}
	fmt.Println("All API Success")
}
