package test

import (
	"farkhanmhd/rest-api/simple"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConnection(t *testing.T) {
	connection, cleanup := simple.InitConnection("Database")
	assert.NotNil(t, connection)
	cleanup()
}
