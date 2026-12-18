//go:build ignore

package main

import "fmt"

func main() {
	const firstName string = "Farkhan"
	const lastName = "Muhammad"

	// Multiple const

	const (
		hello = "Hello"
		world = "World"
	)

	fmt.Println(hello, world)
}
