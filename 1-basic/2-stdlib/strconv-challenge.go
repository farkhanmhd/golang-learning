//go:build ignore

package main

import (
	"errors"
	"fmt"
	"strconv"
)

func ParseAge(input string) (int, error) {
	parsedAge, err := strconv.Atoi(input)

	if err != nil {
		return 0, fmt.Errorf("invalid age %q: %w", input, err)
	}

	if parsedAge < 0 {
		return 0, errors.New("age cannot be negative")
	}

	return parsedAge, nil
}

func main() {
	result1, err := ParseAge("25")

	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println(result1)
	}

	result2, err := ParseAge("abc")

	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println(result2)
	}

	result3, err := ParseAge("-3")

	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println(result3)
	}
}
