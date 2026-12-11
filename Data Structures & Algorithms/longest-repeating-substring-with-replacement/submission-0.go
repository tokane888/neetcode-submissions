import "slices"

func characterReplacement(s string, k int) int {
	l := 0
	longest := 0
	var count [26]int
	for r := 0; r < len(s); r++ {
		count[s[r]-'A']++
		for r - l + 1 - slices.Max(count[:]) > k {
			count[s[l]-'A']--
			l++
		}
		longest = max(longest, r - l + 1)
	}

	return longest
}
