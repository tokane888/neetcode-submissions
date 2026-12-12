func lengthOfLongestSubstring(s string) int {
	seen := make(map[byte]struct{})
	l := 0
	longest := 0
	for r := 0; r < len(s); r++ {
		for {
			if _, dup := seen[s[r]]; dup {
				delete(seen, s[l])
				l++
			} else {
				break
			}
		}		

		longest = max(longest, r - l + 1)
		seen[s[r]] = struct{}{}
	}

	return longest
}
