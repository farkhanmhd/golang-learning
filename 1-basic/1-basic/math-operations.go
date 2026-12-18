//go:build ignore

package main

import "fmt"

func main() {
	var (
		a = 1
		b = 2
		c = 3
		d = 4
		e = 5
		f = 6
	)

	g := a + b - c*d/e%f
	fmt.Println(g)

	g += 5
	fmt.Println(g)

	g++
	fmt.Println(g) // 7

	g--
	fmt.Println(g) // 6
}
