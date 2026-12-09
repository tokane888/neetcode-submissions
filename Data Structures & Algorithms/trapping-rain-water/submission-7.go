func trap(height []int) int {
	l := 0
	r := len(height) - 1
	leftMaxHeight := 0
	rightMaxHeight := 0
	totalAmount := 0
	for l < r {
		leftMaxHeight = max(height[l], leftMaxHeight)
		rightMaxHeight = max(height[r], rightMaxHeight)
		if leftMaxHeight < rightMaxHeight {
			totalAmount += (leftMaxHeight - height[l])
			l++
		} else {
			totalAmount += (rightMaxHeight - height[r])
			r--
		}
	}

	return totalAmount
}
