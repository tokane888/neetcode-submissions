func trap(height []int) int {
	leftHeight := make([]int, len(height))
	rightHeight := make([]int, len(height))
	leftMaxHeight := 0
	rightMaxHeight := 0
	for i := 0; i < len(height); i++ {
		leftMaxHeight = max(leftMaxHeight, height[i])
		leftHeight[i] = leftMaxHeight
	}
	for i := len(height) - 1; i >= 0; i-- {
		rightMaxHeight = max(rightMaxHeight, height[i])
		rightHeight[i] = rightMaxHeight
	}

	totalAmount := 0
	for i := 0; i < len(height); i++ {
		totalAmount += (min(leftHeight[i], rightHeight[i]) - height[i])
	}

	return totalAmount
}
