package tests

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

type Data[T any] struct {
	First  T
	Second T
}

func TestData(t *testing.T) {
	data := Data[string]{
		First:  "Never",
		Second: "Gonna",
	}

	fmt.Println(data)
}

func (d *Data[_]) SayHello(name string) string {
	return "Hello " + name
}

func (d *Data[T]) ChangeFirst(first T) T {
	d.First = first
	return d.First
}

func TestGenericMethod(t *testing.T) {
	data := Data[string]{
		First:  "Never",
		Second: "Gonna",
	}

	assert.Equal(t, "Give", data.ChangeFirst("Give"))
	assert.Equal(t, "Hello You Up", data.SayHello("You Up"))
}
