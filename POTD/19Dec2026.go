func isPrefixString(s string, words []string) bool {
    for _, word := range words {
        rest, found := strings.CutPrefix(s, word)
        if !found {
            return false
        }
        if rest == "" {
            return true
        }
        s = rest
    }

    return false
}
