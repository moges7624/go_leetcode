package main

func maxArea(height []int) int {
	maxArea := 0

	left := 0
	right := len(height) - 1

	for left < right {
		noSlantHeight := min(height[left], height[right])

		maxArea = max(maxArea, noSlantHeight*(right-left))

		if height[left] < height[right] {
			left++
		} else {
			right--
		}
	}

	return maxArea
}
