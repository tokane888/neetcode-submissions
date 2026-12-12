func checkInclusion(s1 string, s2 string) bool {
	l := 0
	for r := 0; r < len(s2); r++ {
		switch {
			case r - l + 1 < len(s1):
				continue
			case r - l + 1 > len(s1):
				l++
		}
		if isAnagram(s1, s2[l:r+1]) {
			return true
		}
	}

	return false
}

// isAnagram comfirm if s1 and s2 is anagram or not.
// prerequisite: len(s1) == len(s2)
func isAnagram(s1, s2 string) bool {
	var count [26]int
	for i, _ := range s1 {
		count[s1[i]-'a']++
		count[s2[i]-'a']--
	}
	for _, val := range count {
		if val != 0 {
			return false
		}
	}

	return true
}