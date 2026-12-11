func isAnagram(s string, t string) bool {
	sCount := make(map[rune]int)
	tCount := make(map[rune]int)
	for _, r := range s {
		sCount[r]++
	}
	for _, r := range t {
		tCount[r]++
	}
	
	if len(sCount) != len(tCount) {
		return false
	}
	for r, count := range sCount {
		if tCount[r] != count {
			return false
		}
	}

	return true
}
