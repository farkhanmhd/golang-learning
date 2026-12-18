//go:build ignore

package main

import "fmt"

func main() {
	// var person map[string]string = map[string]string{}
	// person["name"] = "Farkhan"
	// person["address"] = "Medan"

	// person := map[string]string{
	// 	"name":    "Farkhan",
	// 	"address": "Medan",
	// }

	// fmt.Println(person["name"])
	// fmt.Println(person["address"])
	// fmt.Println(person)

	book := make(map[string]string)
	book["title"] = "Introduction to Golang"
	book["author"] = "Farkhan"
	book["oops"] = "Wrong"

	fmt.Println(book)
	delete(book, "oops")
	fmt.Println(book)
}
