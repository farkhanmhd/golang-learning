//go:build ignore

package main

import (
	"fmt"
	"sort"
)

type User struct {
	Name string
	Age  int
}

func main() {
	users := []User{
		{"Farkhan", 28},
		{"Doni", 27},
		{"Haikal", 24},
		{"Michael", 23},
		{"Chris", 23},
	}

	sort.Slice(users, func(i, j int) bool {
		if users[i].Age == users[j].Age {
			return users[i].Name < users[j].Name
		}

		return users[i].Age < users[j].Age
	})

	fmt.Println(users)
}
