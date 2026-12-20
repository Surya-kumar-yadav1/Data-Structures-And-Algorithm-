class Solution:
    def subArrayRanges(self, nums: list[int]) -> int:
        n = len(nums)
        highs, lows = [], []
        ans = 0

        for r in range(n + 1):
            while highs and (r == n or nums[highs[-1]] <= nums[r]):
                i = highs.pop()
                left = highs[-1] if highs else -1
                ans += nums[i] * (i - left) * (r - i)

            while lows and (r == n or nums[lows[-1]] >= nums[r]):
                i = lows.pop()
                left = lows[-1] if lows else -1
                ans -= nums[i] * (i - left) * (r - i)

            if r < n:
                highs.append(r)
                lows.append(r)

        return ans
