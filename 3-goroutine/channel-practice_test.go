package goroutine_test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestChannel1(t *testing.T) {
	drugChannel := make(chan string)
	wg := &sync.WaitGroup{}
	defer close(drugChannel)

	wg.Add(1)
	wg.Go(func() {
		defer wg.Done()
		time.Sleep(2 * time.Second)
		drugChannel <- "Paracetamol"
	})

	drug := <-drugChannel
	wg.Wait()
	fmt.Printf("Medication ready: %s, The medication is ready for pickup\n", drug)
}

func CheckPaymentStatus(channel chan string) {
	time.Sleep(2 * time.Second)
	channel <- "SUCCESS"
}

func TestChannel2(t *testing.T) {
	channel := make(chan string)
	defer close(channel)
	wg := &sync.WaitGroup{}

	wg.Add(1)
	wg.Go(func() {
		defer wg.Done()
		CheckPaymentStatus(channel)
	})

	status := <-channel
	wg.Wait()
	fmt.Println("Payment Status:", status)
}

func SendNotification(channel chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(2 * time.Second)
	channel <- "Your order is ready to deliver"
}

func ShowNotification(channel <-chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	message := <-channel
	fmt.Println(message)
}

func TestChannel3(t *testing.T) {
	channel := make(chan string)
	defer close(channel)
	wg := &sync.WaitGroup{}
	wg.Add(2)
	go SendNotification(channel, wg)
	go ShowNotification(channel, wg)
	wg.Wait()
}

func TestChannel4(t *testing.T) {
	channel := make(chan string, 2)
	wg := sync.WaitGroup{}

	wg.Add(2)
	go func() {
		defer wg.Done()
		defer close(channel)
		menus := []string{
			"Mie ayam",
			"Nasi goreng",
			"Americano",
			"Latte",
			"Chocolate",
		}

		for _, menu := range menus {
			channel <- menu
		}
	}()

	go func() {
		defer wg.Done()
		for v := range channel {
			fmt.Println("Dapur memasak:", v)
		}
	}()

	wg.Wait()
	fmt.Println("Done")
}

func TestChannel5(t *testing.T) {
	channel := make(chan string)
	wg := sync.WaitGroup{}

	wg.Add(2)
	go func() {
		defer wg.Done()
		defer close(channel)

		for i := 1; i <= 8; i++ {
			channel <- fmt.Sprintf("Baris data ke-%d", i)
		}
	}()

	go func() {
		defer wg.Done()
		for v := range channel {
			fmt.Println(v)
		}
	}()
	wg.Wait()
	fmt.Println("Import selesai")
}

func TestChannel6(t *testing.T) {
	innerChannel := make(chan string)
	outerChannel := make(chan string)

	defer close(innerChannel)
	defer close(outerChannel)

	go func() {
		time.Sleep(2 * time.Second)
		innerChannel <- "25 Degree"
	}()

	go func() {
		time.Sleep(3 * time.Second)
		outerChannel <- "27 Degree"
	}()

	counter := 0
	for {
		select {
		case data := <-innerChannel:
			fmt.Println("Inner sensor", data)
			counter++
		case data := <-outerChannel:
			fmt.Println("Outer sensor", data)
			counter++
		}
		if counter == 2 {
			break
		}
	}
}

func TestChannel7(t *testing.T) {
	channel := make(chan string)
	defer close(channel)

	go func() {
		time.Sleep(3 * time.Second)
		fmt.Println("A new printing job just arrives.")
		channel <- "Report.pdf"
	}()

	for {
		select {
		case data := <-channel:
			fmt.Println("Printing:", data)
			counter++
		default:
			time.Sleep(1 * time.Second)
			fmt.Println("Checking Printer...")
		}
		if counter == 1 {
			break
		}
	}
}
