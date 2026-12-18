//go:build ignore

package main

import "fmt"

func endApp() {
	fmt.Println("End app")
	message := recover()
	fmt.Println("Panic executed. Message:", message)
}

func runApp(error bool) {
	defer endApp()
	if error {
		panic("Ups error")
	}
}

func main() {
	runApp(true)
}
