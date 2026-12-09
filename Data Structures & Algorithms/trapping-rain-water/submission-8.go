func trap(height []int) int {
	l := 0
	r := len(height) - 1
	leftMaxHeight := height[l]
	rightMaxHeight := height[r]
	totalAmount := 0
	for l < r {
		if leftMaxHeight < rightMaxHeight {
			totalAmount += (leftMaxHeight - height[l])
			l++
			leftMaxHeight = max(height[l], leftMaxHeight)
		} else {
			totalAmount += (rightMaxHeight - height[r])
			r--
			rightMaxHeight = max(height[r], rightMaxHeight)
		}
	}

	return totalAmount
}
