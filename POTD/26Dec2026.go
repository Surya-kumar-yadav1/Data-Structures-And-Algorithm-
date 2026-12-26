func toggleLightBulbs(bulbs []int) []int {
    on := map[int]bool{}
    for _, x := range bulbs {
        if on[x] {
            delete(on, x)
        } else {
            on[x] = true
        }
    }

    ans := make([]int, 0, len(on))
    for x := range on {
        ans = append(ans, x)
    }
    slices.Sort(ans)
    return ans
}
