func lengthOfLongestSubstring(s string) int {
	l := 0
	longest := 0
	seen := make(map[byte]int)
	for r := 0; r < len(s); r++ {
		if _, dup := seen[s[r]]; dup {
			l = max(l, seen[s[r]]+1)
		}

		seen[s[r]] = r
		longest = max(longest, r - l + 1)
	}

	return longest
}
