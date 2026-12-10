func maxProfit(prices []int) int {
	l := 0
	maxProfit := 0
	for r := 0; r < len(prices); r++ {
		if prices[l] > prices[r] {
			l = r
		} else {
			maxProfit = max(maxProfit, prices[r] - prices[l])
		}
	}

	return maxProfit
}
