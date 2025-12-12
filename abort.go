package piscine

func Abort(a, b, c, d, e int) int {
	// Put all 5 numbers into a slice
	nums := []int{a, b, c, d, e}

	// Simple bubble sort to avoid importing "sort" (since it's not allowed)
	for i := 0; i < len(nums)-1; i++ {
		for j := 0; j < len(nums)-i-1; j++ {
			if nums[j] > nums[j+1] {
				nums[j], nums[j+1] = nums[j+1], nums[j]
			}
		}
	}

	// Return the middle element (index 2)
	return nums[2]
}
