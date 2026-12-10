func lengthOfLongestSubstring(s string) int {
	l := 0
	best := 0
	seen := make(map[byte]struct{})
	for r := 0; r < len(s); r++ {
		for {
			if _, dup := seen[s[r]]; !dup {
				break
			}
			delete(seen, s[l])
			l++
		}
		best = max(best, r - l + 1)
		seen[s[r]] = struct{}{}
	}

	return best
}
