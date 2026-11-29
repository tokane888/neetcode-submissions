import "slices"

func threeSum(nums []int) [][]int {
	sorted := slices.Clone(nums)
	slices.Sort(sorted)
	results := make([][]int, 0)
	for i := 0; i < len(sorted); i++ {
		if sorted[i] > 0 {
			break
		}
		if i > 0 && sorted[i] == sorted[i-1] {
			continue
		}
		l := i + 1
		r := len(sorted) - 1
		for l < r {
			if l > i+1 && sorted[l] == sorted[l-1] {
				l++
				continue
			}
			switch {
				case sorted[i] + sorted[l] + sorted[r] == 0:
					result := []int{sorted[i], sorted[l], sorted[r]}
					results = append(results, result)
					l++
					r--
				case sorted[i] + sorted[l] + sorted[r] < 0:
					l++
				default:
					r--
			}
		}
	}

	return results
}
