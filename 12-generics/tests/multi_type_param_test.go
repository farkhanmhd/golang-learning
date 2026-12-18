package tests

import (
	"fmt"
	"testing"
)

func MultipleParameter[T any, U any](param1 T, param2 U) {
	fmt.Println(param1)
	fmt.Println(param2)
}

func TestMultiParam(t *testing.T) {
	MultipleParameter("Hello", 100)
	MultipleParameter(100, "Hello")
}
