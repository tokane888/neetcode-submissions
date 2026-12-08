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
		} else if unicode.IsDigit(rs[l]) {
			left = rs[l]
		}
		
		for l < r && !unicode.IsLetter(rs[r]) && !unicode.IsDigit(rs[r]) {
			r--
		}
		if unicode.IsLetter(rs[r]) {
			right = unicode.ToLower(rs[r])
		} else if unicode.IsDigit(rs[r]) {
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
