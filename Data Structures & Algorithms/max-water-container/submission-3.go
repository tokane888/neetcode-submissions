func maxArea(heights []int) int {
	l := 0
	r := len(heights) - 1
	maxHeight := 0
	for l < r {
		maxHeight = max(maxHeight, (r-l) * min(heights[l], heights[r]))
		if heights[l] <= heights[r] {
			l++
		} else {
			r--
		}
	}

	return maxHeight
}
