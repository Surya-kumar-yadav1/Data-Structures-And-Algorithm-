package main

func resultingString(s string) string {
	n := len(s)
	if n == 0 {
		return ""
	}

	consecutive := func(a, b byte) bool {
		diff := int(a) - int(b)
		if diff < 0 {
			diff = -diff
		}
		return diff == 1 || diff == 25
	}

	prv := make([]int, n)
	nxt := make([]int, n)
	for i := 0; i < n; i++ {
		prv[i] = i - 1
		if i+1 == n {
			nxt[i] = -1
		} else {
			nxt[i] = i + 1
		}
	}

	removed := make([]bool, n)
	q := make([]int, 0)
	for i := 0; i+1 < n; i++ {
		if consecutive(s[i], s[i+1]) {
			q = append(q, i)
		}
	}

	head := 0
	for head < len(q) {
		i := q[head]
		head++
		if i == -1 {
			continue
		}
		j := nxt[i]
		if j == -1 {
			continue
		}
		if removed[i] || removed[j] {
			continue
		}

		removed[i] = true
		removed[j] = true
		left := prv[i]
		right := nxt[j]
		if left != -1 {
			nxt[left] = right
		}
		if right != -1 {
			prv[right] = left
		}

		if left != -1 && right != -1 && consecutive(s[left], s[right]) {
			q = append(q, left)
		}
	}

	ans := make([]byte, 0, n)
	for i := 0; i < n; i++ {
		if !removed[i] {
			ans = append(ans, s[i])
		}
	}
	return string(ans)
}
