package main

import (
	"testing"
)

func TestMaxArea(t *testing.T) {
	cases := []struct {
		name     string
		heights  []int
		expected int
	}{
		{
			name:     "valid case",
			heights:  []int{1, 8, 6, 2, 5, 4, 8, 3, 7},
			expected: 49,
		},
		{
			name:     "minimum array with height 1, 1",
			heights:  []int{1, 1},
			expected: 1,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			res := maxArea(tt.heights)

			if res != tt.expected {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.expected, res)
			}
		})
	}
}
