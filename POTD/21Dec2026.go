func possiblyEquals(s1 string, s2 string) bool {
    m, n := len(s1), len(s2)

    type State struct {
        i, j, diff int
    }

    memo := make(map[State]bool)

    isDigit := func(c byte) bool {
        return c >= '0' && c <= '9'
    }

    isLetter := func(c byte) bool {
        return c >= 'a' && c <= 'z'
    }

    var dfs func(int, int, int) bool

    dfs = func(i, j, diff int) bool {
        if i == m && j == n {
            return diff == 0
        }

        state := State{i, j, diff}

        if memo[state] {
            return false
        }

        if i < m && isDigit(s1[i]) {
            num := 0

            for k := i; k < m && k < i+3; k++ {
                if !isDigit(s1[k]) {
                    break
                }

                num = num*10 + int(s1[k]-'0')

                if dfs(k+1, j, diff+num) {
                    return true
                }
            }
        }

        if j < n && isDigit(s2[j]) {
            num := 0

            for k := j; k < n && k < j+3; k++ {
                if !isDigit(s2[k]) {
                    break
                }

                num = num*10 + int(s2[k]-'0')

                if dfs(i, k+1, diff-num) {
                    return true
                }
            }
        }

        if diff > 0 && j < n && isLetter(s2[j]) {
            if dfs(i, j+1, diff-1) {
                return true
            }
        }

        if diff < 0 && i < m && isLetter(s1[i]) {
            if dfs(i+1, j, diff+1) {
                return true
            }
        }

        if diff == 0 && i < m && j < n {
            if isLetter(s1[i]) &&
                isLetter(s2[j]) &&
                s1[i] == s2[j] {

                if dfs(i+1, j+1, 0) {
                    return true
                }
            }
        }

        memo[state] = true
        return false
    }

    return dfs(0, 0, 0)
}
