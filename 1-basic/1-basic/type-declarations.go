//go:build ignore

package main

import "fmt"

func main() {
	type NoKTP string

	var ktpFarkhan NoKTP = "123123213"
	var test string = "222222"
	var convertedTest NoKTP = NoKTP(test)

	fmt.Println(ktpFarkhan)
	fmt.Println(test)
	fmt.Println(convertedTest)
}
