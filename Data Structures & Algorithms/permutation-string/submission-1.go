func checkInclusion(s1 string, s2 string) bool {
	l := 0
	count := [26]int{}
	for i := 0; i < len(s1); i++ {
		count[s1[i]-'a']--
	}
outer:
	for r := 0; r < len(s2); r++ {
		count[s2[r]-'a']++
		switch {
			case r - l + 1 < len(s1):
				continue
			case r - l + 1 > len(s1):
				count[s2[l]-'a']--
				l++
		}
		for _, c := range count {
			if c != 0 {
				continue outer
			}
		}
		return true
	}

	return false
}