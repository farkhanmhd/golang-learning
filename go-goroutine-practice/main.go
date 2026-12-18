package main

import (
	"fmt"
	"time"
)

func sendEmail() {
	fmt.Println("Sending email...")
}

func fetchProducts() {
	fmt.Println("Fetching products...")
}

func main() {
	go sendEmail()
	go fetchProducts()

	fmt.Println("Finished")
	time.Sleep(1 * time.Second)
}
