//go:build ignore

package main

import "fmt"

func main() {

	for counter := 1; counter <= 1; counter++ {
		fmt.Println("Perulangan ke", counter)
	}

	names := []string{"Farkhan", "Chris", "Michael"}
	for i := 0; i < len(names); i++ {
		fmt.Println(names[i])
	}

	for index, name := range names {
		fmt.Println("index", index, "=", name)
	}

	for _, name := range names {
		fmt.Println(name)
	}

	for i := 0; i < 10; i++ {
		if i == 5 {
			break
		}

		fmt.Println("Perulangan ke", i)
	}

	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue
		}

		fmt.Println("Perulangan ke", i)
	}
}
