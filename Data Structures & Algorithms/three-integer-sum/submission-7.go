import "slices"

func threeSum(nums []int) [][]int {
	count := make(map[int]int)	// num => count
	for _, num := range nums {
		count[num]++
	}

	// sorted: [-4,-1,-1,0,1,2]
	sorted := slices.Clone(nums)
	slices.Sort(sorted)
	results := make([][]int, 0)
	for i, _ := range sorted {
		count[sorted[i]]--
		if i > 0 && sorted[i] == sorted[i-1] {
			continue
		}
		
		for j := i + 1; j < len(sorted) - 1; j++ {
			count[sorted[j]]--
			if j > i + 1 && sorted[j] == sorted[j-1] {
				continue
			}
			target := -(sorted[i] + sorted[j])
			if count[target] != 0 {
				result := []int{sorted[i], sorted[j], target}
				results = append(results, result)
			}
		}
		for j := i + 1; j < len(sorted) - 1; j++ {
			count[sorted[j]]++
		}
	}

	return results
}
