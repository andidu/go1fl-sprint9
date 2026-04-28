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
		{
			paramValue: []int{
				73, 28, 91, 14, 65, 39, 82, 57, 11,
				46, 88, 22, 79, 34, 60, 97, 13, 55,
				70, 41, 83, 26, 95, 48, 18, 66, 31,
				52, 99, 37, 74, 20, 87, 63, 12, 58,
				44, 92, 69, 25, 76, 33, 80, 15, 61,
				47, 85, 29, 98, 53, 67, 24, 72, 38,
				89, 16, 62, 43, 77, 30, 96, 54, 21,
				68, 35, 84, 59, 93, 40, 17, 75, 50,
				71, 32, 90, 45, 86, 19, 64, 27, 78,
				36, 49, 94, 23, 56, 81, 42, 51,
			},
			expectedValue: 99,
		},
	}

	for _, test := range tests {
		var max = maximum(test.paramValue)
		assert.Equal(t, max, test.expectedValue)
	}
}

func TestMaxChunks(t *testing.T) {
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
		{
			paramValue: []int{
				73, 28, 91, 14, 65, 39, 82, 57, 11,
				46, 88, 22, 79, 34, 60, 97, 13, 55,
				70, 41, 83, 26, 95, 48, 18, 66, 31,
				52, 99, 37, 74, 20, 87, 63, 12, 58,
				44, 92, 69, 25, 76, 33, 80, 15, 61,
				47, 85, 29, 98, 53, 67, 24, 72, 38,
				89, 16, 62, 43, 77, 30, 96, 54, 21,
				68, 35, 84, 59, 93, 40, 17, 75, 50,
				71, 32, 90, 45, 86, 19, 64, 27, 78,
				36, 49, 94, 23, 56, 81, 42, 51,
			},
			expectedValue: 99,
		},
	}

	for _, test := range tests {
		var max = maxChunks(test.paramValue)
		assert.Equal(t, max, test.expectedValue)
	}
}
