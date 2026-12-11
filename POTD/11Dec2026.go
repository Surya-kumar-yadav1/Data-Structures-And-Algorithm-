func canMakeSubsequence(s string, t string) bool {
	n, m := len(s), len(t)
	if n > m {
		return false
	}

	a := -1
	b := -1

	for i := 0; i < n; i++ {
		ch := s[i]
		for b+1 < m && t[b+1] != ch {
			b++
		}
		b = min(a+1, b+1)

		for a+1 < m && t[a+1] != ch {
			a++
		}
		a++

		if b >= m {
			return false
		}
	}

	return true
}
