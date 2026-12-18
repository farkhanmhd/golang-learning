package tests

import (
	"fmt"
	"testing"
)

type Bag[T any] []T

func PrintBag[T any](bag Bag[T]) {
	for _, value := range bag {
		fmt.Println(value)
	}
}

func TestBag(t *testing.T) {
	names := Bag[string]{"Never", "Gonna", "Give", "You", "Up"}
	PrintBag(names)

	nums := Bag[int]{1, 2, 3}
	PrintBag(nums)
}
