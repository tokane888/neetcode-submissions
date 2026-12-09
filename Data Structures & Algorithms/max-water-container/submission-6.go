func maxArea(heights []int) int {
	l := 0
	r := len(heights) - 1
	maxAmount := 0
	for l < r {
		maxAmount = max(maxAmount, (r - l) * min(heights[l], heights[r]))
		if heights[l] < heights[r] {
			l++
		} else {
			r--
		}
	}

	return maxAmount
}
