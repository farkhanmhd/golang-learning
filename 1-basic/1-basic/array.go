//go:build ignore

package main

import "fmt"

func main() {
	var names [2]string
	names[0] = "Farkhan"
	names[1] = "Muhammad"

	fmt.Println(len(names))

	var values = [3]int{
		90,
		80,
		95,
	}

	fmt.Println(values)

	var test = [...]int{1, 2, 3, 4}
	fmt.Println(len(test))
	test[0] = 0
	fmt.Println(test)

	staffs := [...]string{
		"Farkhan",
		"Eric",
		"Chris",
		"Daffa",
		"Michael",
		"Doni",
		"Haikal",
	}

	slice1 := staffs[4:6]
	fmt.Println(slice1)

	slice2 := staffs[:3]
	fmt.Println(slice2)

	slice3 := staffs[3:]
	fmt.Println(slice3)

	slice4 := staffs[:]
	fmt.Println(slice4)

	fmt.Println("Length of Slice 1 =", len(slice1))
	fmt.Println("Capacity of Slice 1 =", cap(slice1))
}
