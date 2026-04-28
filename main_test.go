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
		assert.Equal(t, len(slice), test.expectedValue)
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		paramValue    []int
		expectedValue int
	}{
		{
			paramValue:    []int{},
			expectedValue: 0,
		},
		{
			paramValue:    []int{-42},
			expectedValue: -42,
		},
		{
			paramValue:    []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			expectedValue: 10,
		},
		{
			paramValue:    []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
			expectedValue: 10,
		},
		{
			paramValue:    []int{6, 5, 4, 3, 2, 1, 10, 9, 8, 7},
			expectedValue: 10,
		},
	}

	for _, test := range tests {
		var max = maximum(test.paramValue)
		assert.Equal(t, max, test.expectedValue)
	}
}
