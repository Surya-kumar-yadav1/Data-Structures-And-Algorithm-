class Solution:
    def minDeletion(self, s: str, k: int) -> int:
        freq = [0] * 26
        distinct = 0
        for ch in s:
            i = ord(ch) - 97
            if freq[i] == 0:
                distinct += 1
            freq[i] += 1
        remove = distinct - k
        if remove <= 0:
            return 0

        cnt = [0] * 17
        for f in freq:
            if f:
                cnt[f] += 1

        ans, f = 0, 1
        while remove > 0:
            take = min(cnt[f], remove)
            ans += take * f
            remove -= take
            f += 1
        return ans
