//go:build ignore

package main

import "fmt"

func main() {
	days := [...]string{
		"Monday",
		"Tuesday",
		"Wednesday",
		"Thursday",
		"Friday",
		"Saturday",
		"Sunday",
	}

	daySlice1 := days[5:]
	fmt.Println(daySlice1)

	daySlice1[0] = "Saturday Updated"
	daySlice1[1] = "Sunday Updated"

	daySlice2 := append(daySlice1, "Libur Baru")
	daySlice2[0] = "Old Saturday"
	fmt.Println(daySlice1)
	fmt.Println(daySlice2)
	fmt.Println(days)

	var newSlice []string = make([]string, 2, 5)
	newSlice[0] = "Farkhan"
	newSlice[1] = "Muhammad"

	fmt.Println(newSlice)
	fmt.Println(len(newSlice))
	fmt.Println(cap(newSlice))

	newSlice2 := append(newSlice, "Ganteng")
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))

	newSlice2[0] = "Test"
	fmt.Println(newSlice2)
	fmt.Println(newSlice)

	fromSlice := days[:]
	toSlice := make([]string, len(fromSlice), cap(fromSlice))
	copy(toSlice, fromSlice)
	fmt.Println(fromSlice)
	fmt.Println(toSlice)

	testSlice := []int{1, 2, 3, 4, 5}

	addedTestSlice := append(testSlice, 6)
	fmt.Println(addedTestSlice)
}
