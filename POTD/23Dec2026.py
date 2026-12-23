class Solution:
    def appealSum(self, s: str) -> int:
        last = {}
        curr = ans = 0

        for i, c in enumerate(s):
            curr += i - last.get(c, -1)
            ans += curr
            last[c] = i

        return ans
