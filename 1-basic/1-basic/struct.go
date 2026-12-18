//go:build ignore

package main

import "fmt"

type Customer struct {
	Name, Address string
	Age           int
}

func (customer Customer) sayHello(name string) {
	fmt.Println("Hello", name, "my name is", customer.Name)
}

func main() {
	person := Customer{
		Name:    "Person",
		Address: "Test",
		Age:     28,
	}

	person2 := Customer{"Person2", "Test2", 28}

	fmt.Println(person)
	fmt.Println(person2)

	person.sayHello("Nigga")
}
