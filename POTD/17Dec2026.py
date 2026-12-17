class Solution:
    def longestArithmetic(self, nums: List[int]) -> int:
        n = len(nums)
        L = [1] * n
        for i in range(1, n):                                    # Step 1: run ending at i
            if i >= 2 and nums[i] - nums[i - 1] == nums[i - 1] - nums[i - 2]:
                L[i] = L[i - 1] + 1
            else:
                L[i] = 2
        R = [1] * n
        for i in range(n - 2, -1, -1):                           # Step 2: run starting at i
            if i <= n - 3 and nums[i + 1] - nums[i] == nums[i + 2] - nums[i + 1]:
                R[i] = R[i + 1] + 1
            else:
                R[i] = 2
        best = max(L)                                            # Step 3: no change
        for i in range(n):                                       # Step 4: change nums[i]
            if i >= 1:
                best = max(best, L[i - 1] + 1)                   # extend the left run
            if i <= n - 2:
                best = max(best, R[i + 1] + 1)                   # extend the right run
            if 1 <= i <= n - 2 and (nums[i + 1] - nums[i - 1]) % 2 == 0:
                d = (nums[i + 1] - nums[i - 1]) // 2             # the middle value fits
                left = L[i - 1] if i >= 2 and nums[i - 1] - nums[i - 2] == d else 1
                right = R[i + 1] if i <= n - 3 and nums[i + 2] - nums[i + 1] == d else 1
                best = max(best, left + 1 + right)               # join both runs
        return min(best, n)                                      # Step 5
