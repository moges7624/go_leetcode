package main

import (
	"slices"
	"testing"
)

func TestRotate(t *testing.T) {
	tests := []struct {
		name     string
		matrix   [][]int
		expected [][]int
	}{
		{
			name:     "3 * 3 slice",
			matrix:   [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}},
			expected: [][]int{{7, 4, 1}, {8, 5, 2}, {9, 6, 3}},
		},
		{
			name:     "4 * 4 slice",
			matrix:   [][]int{{5, 1, 9, 11}, {2, 4, 8, 10}, {13, 3, 6, 7}, {15, 14, 12, 16}},
			expected: [][]int{{15, 13, 2, 5}, {14, 3, 4, 1}, {12, 6, 8, 9}, {16, 7, 10, 11}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rotate(test.matrix)

			for i := range test.matrix {
				if !slices.Equal(test.matrix[i], test.expected[i]) {
					t.Errorf("%s, expected: %v, got: %v", test.name, test.expected, test.matrix)
					return
				}
			}
		})
	}
}
