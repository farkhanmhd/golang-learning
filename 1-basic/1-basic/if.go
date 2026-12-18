//go:build ignore

package main

import "fmt"

func main() {
	name := "Farkhan"

	if name == "Farkhan" {
		fmt.Println("Hello Farkhan")
	} else if name == "Name" {
		fmt.Println("Hello World!")
	} else {
		fmt.Println("Else statement")
	}

	if length := len(name); length > 5 {
		fmt.Println("Too many characters (Max 5)")
	} else {
		fmt.Println("Okay")
	}
}
