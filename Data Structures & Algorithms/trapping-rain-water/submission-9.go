func trap(height []int) int {
	// How to calc amount of index i?
	//   need
	//     leftMaxHeight
	//     rightMaxHeight
	//   formula to calc amount at i
	//     min(leftMaxHeight, rightMaxHeight) - height[i]

	l := 0
	r := len(height) - 1
	leftMaxHeight := height[0]
	rightMaxHeight := height[len(height) - 1]
	totalAmount := 0
	for l < r {
		leftMaxHeight = max(leftMaxHeight, height[l])
		rightMaxHeight = max(rightMaxHeight, height[r])
		if leftMaxHeight < rightMaxHeight {
			// amount of l
			totalAmount += (leftMaxHeight - height[l])
			l++
		} else {
			// amount of r
			totalAmount += (rightMaxHeight - height[r])
			r--
		}
	}

	return totalAmount
}
