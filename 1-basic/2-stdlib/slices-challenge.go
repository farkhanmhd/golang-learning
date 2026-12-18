//go:build ignore

package main

import (
	"fmt"
	"slices"
)

type User struct {
	Name string
	Age  int
}

func main() {
	visitors := []string{"user3", "user1", "user2", "user1", "user3", "user2"}

	slices.Sort(visitors)
	visitors = slices.Compact(visitors)

	for i := range visitors {
		fmt.Println(visitors[i])
	}

	users := []User{
		{"Farkhan", 28},
		{"Doni", 27},
		{"Haikal", 24},
		{"Chris", 23},
	}

	slices.SortFunc(users, func(a, b User) int {
		if a.Age < b.Age {
			return -1
		}

		if a.Age == b.Age {
			return 0
		}

		return 1
	})

	fmt.Println(users)

	index := slices.IndexFunc(users, func(u User) bool {
		return u.Name == "Farkhan"
	})

	fmt.Println(index)
}
