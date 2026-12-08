import "slices"

func threeSum(nums []int) [][]int {
	sorted := slices.Clone(nums)
	slices.Sort(sorted)
	results := make([][]int, 0)
	for i := 0; i < len(sorted) - 2; i++ {
		if sorted[i] > 0 {
			break
		}
		if i > 0 && sorted[i] == sorted[i-1] {
			continue
		}
		j := i + 1
		k := len(sorted) -1
		for j < k {
			switch {
				case sorted[i] + sorted[j] + sorted[k] == 0:
					results = append(results, []int{sorted[i], sorted[j], sorted[k]})
					j++
					k--
					for j < k && sorted[j] == sorted[j-1] {
						j++
					}
				case sorted[i] + sorted[j] + sorted[k] < 0:
					j++
				default:
					k--
			}
		}
		
	}

	return results
}
