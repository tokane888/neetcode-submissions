func maxArea(heights []int) int {
	l := 0
	r := len(heights) - 1
	maxAmount := 0
	for l < r {
		maxAmount = max(maxAmount, (r - l) * min(heights[l], heights[r]))
		switch {
			case heights[l] < heights[r]:
				lHeight := heights[l]
				l++
				for l < r && heights[l] < lHeight {
					l++
				}
			case heights[l] > heights[r]:
				rHeight := heights[r]
				r--
				for l < r && heights[r] < rHeight {
					r--
				}
			default:
				l++
				r--
		}
	}

	return maxAmount
}
