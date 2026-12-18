//go:build ignore

package main

import "fmt"

type HasName interface {
	GetName() string
}

func SayHello(value HasName) {
	fmt.Println("Hello", value.GetName())
}

type Person struct {
	Name string
}

type Animal struct {
	Name string
}

func (person Person) GetName() string {
	return person.Name
}

func (animal Animal) GetName() string {
	return animal.Name
}

func Ups() any {
	return 1
}

func main() {
	person := Person{Name: "test"}
	SayHello(person)

	animal := Animal{Name: "Kucing"}
	SayHello(animal)

	var empty any = Ups()
	fmt.Println(empty)
}
