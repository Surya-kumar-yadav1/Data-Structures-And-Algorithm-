func appealSum(s string) int64 {
    var last [26]int
    for i := range last {
        last[i] = -1
    }

    var curr, ans int64
    for i := 0; i < len(s); i++ {
        c := s[i] - 'a'
        curr += int64(i - last[c])
        ans += curr
        last[c] = i
    }
    return ans
}
