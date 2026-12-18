package test

import (
	"farkhanmhd/rest-api/simple"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSimpleServiceError(t *testing.T) {
	tests := []struct {
		name      string
		isError   bool
		wantError bool
	}{
		{
			name:      "Error when isError is true",
			isError:   true,
			wantError: true,
		},
		{
			name:      "Success when isError is false",
			isError:   false,
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			simpleService, err := simple.InitService(tt.isError)

			if tt.wantError {
				assert.Error(t, err)
				assert.Nil(t, simpleService)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, simpleService)
			}
		})
	}
}
