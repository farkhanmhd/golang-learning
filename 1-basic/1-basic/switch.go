//go:build ignore

package main

import "fmt"

func main() {
	name := "farg"

	switch name {
	case "Farkhan":
		fmt.Println("Handsome")
	case "Doni":
		fmt.Println("Black")
	default:
		fmt.Println("Hello")
	}

	switch length := len(name); length > 5 {
	case true:
		fmt.Println("Too many characters (Max 5)")
	case false:
		fmt.Println("OK")
	}

	length := len(name)

	switch {
	case length > 10:
		fmt.Println("Too many characters (Max 10)")
	case length > 5:
		fmt.Println("Too many characters (Max 5)")
	default:
		fmt.Println("OK")
	}
}
