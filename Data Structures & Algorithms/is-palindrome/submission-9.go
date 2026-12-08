func isPalindrome(s string) bool {
	rs := []rune(s)
	l := 0
	r := len(rs) - 1
	for l < r {
		for l < r && !isAlphaNumeric(rs[l]) {
			l++
		}
		for l < r && !isAlphaNumeric(rs[r]) {
			r--
		}
		if unicode.ToLower(rs[l]) != unicode.ToLower(rs[r]) {
			return false
		}

		l++
		r--
	}

	return true
}

func isAlphaNumeric(r rune) bool {
	return unicode.IsDigit(r) || unicode.IsLetter(r)
}
