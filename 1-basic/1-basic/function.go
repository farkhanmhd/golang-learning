//go:build ignore

package main

import "fmt"

func sayHello() {
	fmt.Println("Hello")
}

func sayHelloTo(firstName string, lastName string) {
	fmt.Println("Hello", firstName, lastName)
}

func getHello(name string) string {
	return "Hello " + name
}

func getFullName() (string, string) {
	return "First", "Last"
}

func getCompleteName() (firstName, middleName, lastName string) {
	firstName = "First"
	middleName = "Middle"
	lastName = "Last"
	return firstName, middleName, lastName
}

func sumAll(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}

	return total
}

func getGoodBye(name string) string {
	return "Good Bye " + name
}

type Filter func(string) string

func sayHelloWithFilter(name string, filter Filter) {
	filteredName := filter(name)
	fmt.Println("Hello", filteredName)
}

func spamFilter(name string) string {
	if name == "kasar" {
		return "..."
	} else {
		return name
	}
}

type Blacklist func(string) bool

func registerUser(name string, blacklist Blacklist) {
	if blacklist(name) {
		fmt.Println("Blocked")
	} else {
		fmt.Println("Welcome")
	}

}

func factorialLoop(value int) int {
	result := 1
	for i := value; i > 0; i-- {
		result *= i
	}

	return result
}

func recursiveFactorial(value int) int {
	if value == 1 {
		return 1
	} else {
		return value * recursiveFactorial(value-1)
	}
}

func main() {
	// total := sumAll(1, 2, 3, 4, 5)

	// numbers := []int{10, 10, 10, 10, 10}

	// fmt.Println(sumAll(numbers...))
	// fmt.Println(total)

	// goodbye := getGoodBye
	// fmt.Println(goodbye("Bro"))

	// name := "test"
	// checkSpam := spamFilter

	// sayHelloWithFilter(name, checkSpam)
	// blacklist := func(name string) bool {
	// 	return name == "kasar"
	// }

	// registerUser("test", blacklist)
	// registerUser("kasar", func(name string) bool {
	// 	return name == "kasar"
	// })

	// fmt.Println(factorialLoop(5))

	fmt.Println(recursiveFactorial(5))
}
