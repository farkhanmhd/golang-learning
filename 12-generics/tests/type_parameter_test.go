package tests

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Length[T any](param T) T {
	fmt.Println(param)
	return param
}

func TestSample(t *testing.T) {
	var result string = Length[string]("Test")
	assert.Equal(t, "Test", result)

	var resultNumber int = Length[int](1)
	assert.Equal(t, 1, resultNumber)
}
