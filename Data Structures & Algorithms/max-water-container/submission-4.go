func maxArea(heights []int) int {
	l := 0
	r := len(heights) - 1
	maxAmount := 0
	for l < r {
		maxAmount = max(maxAmount, (r - l) * min(heights[l], heights[r]))
		switch {
			case heights[l] < heights[r]:
				l++
			default:
				r--
		}
	}

	return maxAmount
}
