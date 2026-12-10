func maxProfit(prices []int) int {
	// 2 pointer method? sliding window method?

	l := 0
	r := 1
	maxProfit := 0
	for r < len(prices) {
		if prices[l] > prices[r] {
			l = r
		} else {
			for r < len(prices) - 1 && prices[r] < prices[r+1] {
				r++
			}
			maxProfit = max(maxProfit, prices[r] - prices[l])
			r++
		}
	}

	return maxProfit
}
