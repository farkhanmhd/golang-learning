//go:build ignore

package main

import "fmt"

func main() {
	var (
		name1       = "a"
		name2       = "b"
		result bool = name1 <= name2
	)

	fmt.Println(result)
}
