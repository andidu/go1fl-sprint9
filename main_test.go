package main

import (
	"testing"

	"github.com/magiconair/properties/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		paramValue    int
		expectedValue int
	}{
		{
			paramValue:    -1,
			expectedValue: 0,
		},
		{
			paramValue:    0,
			expectedValue: 0,
		},
		{
			paramValue:    1,
			expectedValue: 1,
		},
		{
			paramValue:    1_000,
			expectedValue: 1_000,
		},
	}

	for _, test := range tests {
		var slice = generateRandomElements(test.paramValue)
		assert.Equal(t, test.expectedValue, len(slice))
	}
}
