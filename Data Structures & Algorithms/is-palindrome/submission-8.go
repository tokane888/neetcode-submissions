func isPalindrome(s string) bool {
	rs := []rune(s)
	l := 0
	r := len(s) - 1 
	var left, right rune
	for l < r {
		for l < r && !unicode.IsLetter(rs[l]) && !unicode.IsDigit(rs[l]) {
			l++
		}
		if unicode.IsLetter(rs[l]) {
			left = unicode.ToLower(rs[l])
		} else {
			left = rs[l]
		}

		for l < r && !unicode.IsLetter(rs[r]) && !unicode.IsDigit(rs[r]) {
			r--
		}
		if unicode.IsLetter(rs[r]) {
			right = unicode.ToLower(rs[r])
		} else {
			right = rs[r]
		}

		if left != right {
			return false
		}
		l++
		r--
	}

	return true
}
