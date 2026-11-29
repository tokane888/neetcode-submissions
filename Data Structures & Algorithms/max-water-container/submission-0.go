func maxArea(heights []int) int {
	maxAmount := 0
	maxLeftHeight := 0
	for l := 0; l < len(heights)-1; l++ {
		if heights[l] < maxLeftHeight {
			continue
		}
		maxLeftHeight = heights[l]
		maxRightHeight := 0
		for r := len(heights) - 1; r > l; r-- {
			if heights[r] < maxRightHeight {
				continue
			}
			maxRightHeight = heights[r]
			amount := (r - l) * min(heights[l], heights[r])
			maxAmount = max(amount, maxAmount)
		}
	}

	return maxAmount
}