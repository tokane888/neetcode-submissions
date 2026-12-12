func maxProfit(prices []int) int {
	l := 0
	bestProfit := 0
	lowestPrice := prices[0]
	for r := 1; r < len(prices); r++ {
		if prices[r] < lowestPrice {
			lowestPrice = prices[r]
			l = r
		} else {
			bestProfit = max(bestProfit, prices[r] - prices[l])
		}
	}

	return bestProfit
}
