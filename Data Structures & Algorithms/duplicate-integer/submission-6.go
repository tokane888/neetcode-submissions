func hasDuplicate(nums []int) bool {
	seen := make(map[int]struct{})
	for i := 0; i < len(nums); i++ {
		if _, ok := seen[nums[i]]; ok {
			return true
		}
		seen[nums[i]] = struct{}{}
	}

	return false
}
