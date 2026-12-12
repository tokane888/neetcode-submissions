func checkInclusion(s1 string, s2 string) bool {
	if len(s1) > len(s2) {
		return false
	}

	count := [26]int{}
	for i := 0; i < len(s1); i++ {
		count[s1[i]-'a']--
	}
outer:
	for r := 0; r < len(s2); r++ {
		count[s2[r]-'a']++
		if r + 1 >= len(s1) {
			for _, c := range count {
				if c != 0 {
					count[s2[r-len(s1)+1]-'a']--
					continue outer
				}
			}
		} else {
			continue
		}
		
		return true
	}

	return false
}