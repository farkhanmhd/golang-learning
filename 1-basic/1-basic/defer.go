//go:build ignore

package main

import "fmt"

func logging() {
	fmt.Println("Function executed")
}

func runApplication() {
	defer logging()
	fmt.Println("Running App")
}

func main() {
	runApplication()
}
