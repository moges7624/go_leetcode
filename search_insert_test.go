package main

import "testing"

func TestSearchInsert(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		target   int
		expected int
	}{
		{
			name:     "target exists",
			nums:     []int{1, 3, 5, 6},
			target:   4,
			expected: 2,
		},
		{
			name:     "target doesn't exists",
			nums:     []int{1, 3, 5, 6},
			target:   2,
			expected: 1,
		},
		{
			name:     "target doesn't exists",
			nums:     []int{1, 3, 5, 6},
			target:   7,
			expected: 4,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := searchInsert(test.nums, test.target)
			if res != test.expected {
				t.Errorf("expected %d, got %d", test.expected, res)
			}
		})
	}
}
