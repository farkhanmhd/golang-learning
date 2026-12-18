//go:build ignore

package main

import (
	"errors"
	"fmt"
)

func Divide(val int, denominator int) (int, error) {
	if denominator == 0 {
		return 0, errors.New("Cannot divide with 0")
	} else {
		return val / denominator, nil
	}
}

func main() {
	result, err := Divide(100, 0)

	if err == nil {
		fmt.Println("Result", result)
	} else {
		fmt.Println("Error", err.Error())
	}
}
