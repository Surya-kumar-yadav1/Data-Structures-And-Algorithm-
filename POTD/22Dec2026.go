func minDeletion(s string, k int) int {
    var freq [26]int
    distinct := 0
    for i := 0; i < len(s); i++ {
        if freq[s[i]-'a'] == 0 {
            distinct++
        }
        freq[s[i]-'a']++
    }
    remove := distinct - k
    if remove <= 0 {
        return 0
    }

    var cnt [17]int
    for _, f := range freq {
        if f > 0 {
            cnt[f]++
        }
    }

    ans := 0
    for f := 1; remove > 0; f++ {
        take := cnt[f]
        if remove < take {
            take = remove
        }
        ans += take * f
        remove -= take
    }
    return ans
}
