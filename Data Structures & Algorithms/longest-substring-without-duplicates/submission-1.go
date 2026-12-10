func lengthOfLongestSubstring(s string) int {
	l := 0
	best := 0
	seen := make(map[byte]int)	// byte -> index of its last occurrence
	for r := 0; r < len(s); r++ {
		if idx, dup := seen[s[r]]; dup {
			l = max(l, idx+1)
		}
		seen[s[r]] = r
		best = max(best, r-l+1)
	}

	return best
}
