func twoSum(nums []int, target int) []int {
    seen := make(map[int]int)	// val => idx
	seen[nums[0]] = 0
	for i := 1; i < len(nums); i++ {
		if _, ok := seen[target - nums[i]]; ok {
			return []int{seen[target - nums[i]], i}
		}
		seen[nums[i]] = i
	}

	return nil
}
