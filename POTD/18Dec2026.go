func minimumCost(nums []int, cost []int, k int) int64 {
    n := len(nums)
    P := make([]int64, n+1)
    C := make([]int64, n+1)
    dp := make([]int64, n+1)

    for i := 0; i < n; i++ {
        P[i+1] = P[i] + int64(nums[i])
        C[i+1] = C[i] + int64(cost[i])
        dp[i+1] = 1<<63 - 1
    }

    for l := 0; l < n; l++ {
        base := dp[l] + int64(k)*(C[n]-C[l])
        for r := l + 1; r <= n; r++ {
            candidate := base + P[r]*(C[r]-C[l])
            if candidate < dp[r] {
                dp[r] = candidate
            }
        }
    }

    return dp[n]
}
