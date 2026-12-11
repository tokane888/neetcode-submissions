func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sCount := make(map[rune]int)
	tCount := make(map[rune]int)
	for i, r := range s {
		sCount[r]++
		tCount[rune(t[i])]++
	}

	for k, count := range sCount {
		if count != tCount[k] {
			return false
		}
	}

	return true
}
