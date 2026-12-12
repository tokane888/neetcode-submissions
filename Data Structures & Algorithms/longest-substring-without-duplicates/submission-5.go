func lengthOfLongestSubstring(s string) int {
	seen := make(map[byte]int)	// char => index of the char last seen
	l := 0
	longest := 0
	for r := 0; r < len(s); r++ {
		// l,r,longest = 0,0,0
		// l,r,longest = 0,1,1
		// l,r,longest = 0,2,2
		// l,r,longest = 2,3,2
		// l,r,longest = 
		if _, dup := seen[s[r]]; dup {
			l = max(l, seen[s[r]] + 1)
			delete(seen, s[r])
		}

		longest = max(longest, r - l + 1)
		seen[s[r]] = r
	}

	return longest
}
