func subArrayRanges(nums []int) int64 {
    n := len(nums)
    highs, lows := []int{}, []int{}
    var ans int64

    top := func(s []int) int {
        if len(s) == 0 {
            return -1
        }
        return s[len(s)-1]
    }

    for r := 0; r <= n; r++ {
        for len(highs) > 0 && (r == n || nums[top(highs)] <= nums[r]) {
            i := top(highs)
            highs = highs[:len(highs)-1]
            left := top(highs)
            ans += int64(nums[i]) * int64(i-left) * int64(r-i)
        }

        for len(lows) > 0 && (r == n || nums[top(lows)] >= nums[r]) {
            i := top(lows)
            lows = lows[:len(lows)-1]
            left := top(lows)
            ans -= int64(nums[i]) * int64(i-left) * int64(r-i)
        }

        if r < n {
            highs = append(highs, r)
            lows = append(lows, r)
        }
    }
    return ans
}
