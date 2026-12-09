func matchReplacement(s string, sub string, mappings [][]byte) bool {
    var canMap [128][128]bool
    for c := 0; c < 128; c++ {
        canMap[c][c] = true
    }
    for _, m := range mappings {
        canMap[m[0]][m[1]] = true
    }

    n, m := len(s), len(sub)
    for i := 0; i <= n-m; i++ {
        j := 0
        for j < m && canMap[sub[j]][s[i+j]] {
            j++
        }
        if j == m {
            return true
        }
    }
    return false
}
