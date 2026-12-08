func twoSum(numbers []int, target int) []int {
	l := 0
	r := len(numbers) - 1
	for l < r {
		switch {
			case numbers[l] + numbers[r] == target:
				return []int{l + 1, r + 1}
			case numbers[l] + numbers[r]  < target:
				l++
			default:
				r--
		}
	}

	return nil
}
