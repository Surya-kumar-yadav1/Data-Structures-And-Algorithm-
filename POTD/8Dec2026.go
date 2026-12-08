func minimumAverageDifference(nums []int) int {
    n := len(nums)
    var rightSum int64 = 0
    for _, x := range nums {
        rightSum += int64(x)
    }

    var leftSum int64 = 0
    var minDiff int64 = 1<<63 - 1
    bestIndex := 0

    for i := 0; i < n; i++ {
        leftSum += int64(nums[i])
        rightSum -= int64(nums[i])

        leftAvg := leftSum / int64(i+1)
        var rightAvg int64 = 0
        if i != n-1 {
            rightAvg = rightSum / int64(n-1-i)
        }
        diff := leftAvg - rightAvg
        if diff < 0 {
            diff = -diff
        }

        if diff < minDiff {
            minDiff = diff
            bestIndex = i
        }
    }

    return bestIndex
}
