func maxProfit(prices []int) int {
	maxProfit := 0
	i := 0
	j := 1
	for i < len(prices) - 1 {
		for j + 1 < len(prices) && prices[j] < prices[j+1] {
			j++
		}
		for i + 1 < j && prices[i] > prices[i+1] {
			i++
		}
		maxProfit = max(maxProfit, prices[j] - prices[i])
		if j < len(prices) - 1 {
			j++
		} else {
			i++
		}
	}

	return maxProfit
}
