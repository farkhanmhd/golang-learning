//go:build ignore

package main

import (
	"errors"
	"fmt"
)

var (
	ValidationError = errors.New("Validation Error")
	NotFoundError   = errors.New("Not Found")
)

func GetById(id string) error {
	if id == "" {
		return ValidationError
	}

	if id != "test" {
		return NotFoundError
	}

	return nil
}

func main() {
	err := GetById("tes")

	if err != nil {
		if errors.Is(err, ValidationError) {
			fmt.Println("Validation Error")
		} else if errors.Is(err, NotFoundError) {
			fmt.Println("Not Found")
		} else {
			fmt.Println("Unknown Error")
		}
	}
}
