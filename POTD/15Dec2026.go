func findFarmland(land [][]int) [][]int {
    m, n := len(land), len(land[0])
    ans := [][]int{}

    for r := 0; r < m; r++ {
        for c := 0; c < n; c++ {
            if land[r][c] == 1 &&
                (r == 0 || land[r-1][c] == 0) &&
                (c == 0 || land[r][c-1] == 0) {

                bottom, right := r, c

                for bottom+1 < m && land[bottom+1][c] == 1 {
                    bottom++
                }

                for right+1 < n && land[r][right+1] == 1 {
                    right++
                }

                ans = append(ans, []int{r, c, bottom, right})
            }
        }
    }

    return ans
}
