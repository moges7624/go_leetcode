package main

import "testing"

func TestLongestCommonPrefix(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected string
	}{
		{
			name:     "standard case",
			input:    []string{"flower", "flow", "flight"},
			expected: "fl",
		},
		{
			name:     "same string inputs",
			input:    []string{"flower", "flower", "flower", "flower", "flower"},
			expected: "flower",
		},
		{
			name:     "no common prefix",
			input:    []string{"dog", "racecar", "car"},
			expected: "",
		},
		{
			name:     "empty strings",
			input:    []string{"", ""},
			expected: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := longestCommonPrefix(test.input)
			if result != test.expected {
				t.Errorf("%s: expected %s got %s", test.name, test.expected, result)
			}
		})
	}
}
