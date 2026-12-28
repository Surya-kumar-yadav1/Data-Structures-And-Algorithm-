class Solution:
    def minLights(self, lights: List[int]) -> int:
        n = len(lights)
        diff = [0] * (n + 1)
        for i, v in enumerate(lights):
            if v > 0:
                diff[max(0, i - v)] += 1
                diff[min(n - 1, i + v) + 1] -= 1

        ans = cov = 0
        for i in range(n):
            cov += diff[i]
            if cov == 0:
                ans += 1
                cov += 1
                diff[min(n - 1, i + 2) + 1] -= 1
        return ans
