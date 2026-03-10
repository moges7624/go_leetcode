package main

func searchRange(nums []int, target int) []int {
	first := binarySearch(nums, target, true)
	last := binarySearch(nums, target, false)

	return []int{first, last}
}

func binarySearch(nums []int, target int, letfBias bool) int {
	l := 0
	r := len(nums) - 1
	i := -1

	for l <= r {
		m := (l + r) / 2

		if nums[m] == target {
			i = m
			if letfBias {
				r = m - 1
			} else {
				l = m + 1
			}
		} else if nums[m] < target {
			l = m + 1
		} else if nums[m] > target {
			r = m - 1
		}
	}

	return i
}
