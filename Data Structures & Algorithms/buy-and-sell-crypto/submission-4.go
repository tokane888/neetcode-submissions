func maxProfit(prices []int) int {
	// sliding window method
	// i < j
	// check all (j - lowest i) against every j
	profit := 0
	i := 0
	j := i + 1
	for j < len(prices) {
		for i < j && prices[j] < prices[i] {
			i = j
		}
		for j < len(prices) - 1 && prices[j + 1] > prices[j] {
			j++
		}

		profit = max(profit, prices[j] - prices[i])
		j++
	}

	return profit
}
