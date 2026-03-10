package main

import (
	"slices"
	"testing"
)

func TestSearchRange(t *testing.T) {
	tests := []struct {
		name     string
		arr      []int
		target   int
		expected []int
	}{
		{
			name:     "Standard case",
			arr:      []int{5, 7, 7, 8, 8, 10},
			target:   8,
			expected: []int{3, 4},
		},
		{
			name:     "Only one occurence",
			arr:      []int{5, 7, 7, 8, 8, 10},
			target:   5,
			expected: []int{0, 0},
		},
		{
			name:     "No target in arr",
			arr:      []int{5, 7, 7, 8, 8, 10},
			target:   4,
			expected: []int{-1, -1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := searchRange(tt.arr, tt.target)
			if !slices.Equal(result, tt.expected) {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.expected, result)
			}
		})
	}
}
