func trap(height []int) int {
	leftMax := make([]int, len(height))
	rightMax := make([]int, len(height))
	leftMax = append(leftMax, height[0])
	totalAmount := 0
	for i := 1; i < len(height); i++ {
		leftMax[i] = max(leftMax[i-1], height[i-1])
	}
	rightMax[len(height)-1] = 0
	for i := len(height) - 2; i >= 0; i-- {
		rightMax[i] = max(rightMax[i+1], height[i+1])
	}

	for i := 1; i < len(height); i++ {
		if min(leftMax[i], rightMax[i])-height[i] > 0 {
			amount := min(leftMax[i], rightMax[i]) - height[i]
			totalAmount += amount
		}
	}

	return totalAmount
}