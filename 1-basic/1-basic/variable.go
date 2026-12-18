//go:build ignore

package main

import "fmt"

func main() {
	var name string

	name = "Farkhan"
	fmt.Println(name)

	name = "Farkhan Muhammad"
	fmt.Println(name)

	var testString = "Test"
	fmt.Println(testString)

	testString = "UpdatedTest"
	fmt.Println(testString)

	var numberTest = 12
	fmt.Println(numberTest)

	noVar := "Declared without var" // := only once
	fmt.Println(noVar)

	noVar = "Updated noVar"
	fmt.Println(noVar)

	// Multiple var
	var (
		firstName = "Farkhan"
		lastName  = "Muhammad"
	)

	fmt.Println(firstName)
	fmt.Println(lastName)

	var testNumber int = 32
	fmt.Print(testNumber)
}
