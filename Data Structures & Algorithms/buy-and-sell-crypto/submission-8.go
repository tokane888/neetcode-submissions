func maxProfit(prices []int) int {
	best := 0
	l := 0
	lowest := prices[0]
	for r := 1; r < len(prices); r++ {
		best = max(best, prices[r] - prices[l])
		if prices[r] < lowest {
			lowest = prices[r]
			l = r
		}
	}

	return best
}
