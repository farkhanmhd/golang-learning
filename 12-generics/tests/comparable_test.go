package tests

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Equal[T comparable](arg1, arg2 T) bool {
	if arg1 == arg2 {
		return true
	}

	return false
}

func TestEqual(t *testing.T) {
	assert.True(t, Equal("a", "a"))
	assert.True(t, Equal(100, 100))
	assert.False(t, Equal(false, true))
}
