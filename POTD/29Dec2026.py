import numpy as np

class Solution:
    def maxProfit(self, n: int, edges: List[List[int]], score: List[int]) -> int:
        if not edges:
            return sum(i * s for i, s in enumerate(sorted(score), 1))

        pre = [0] * n
        for u, v in edges:
            pre[v] |= 1 << u

        # bits[mask] = number of placed nodes
        bits = np.zeros(1, dtype=np.int8)
        for _ in range(n):
            bits = np.concatenate((bits, bits + 1))

        dp = np.full(1 << n, -1, dtype=np.int32)
        dp[0] = 0

        for placed in range(n):
            masks = np.flatnonzero(bits == placed)
            masks = masks[dp[masks] >= 0]

            for v in range(n):
                bit = 1 << v
                # v is unplaced and all its prerequisites are placed
                src = masks[(masks & (pre[v] | bit)) == pre[v]]
                dst = src | bit
                dp[dst] = np.maximum(dp[dst], dp[src] + (placed + 1) * score[v])

        return int(dp[-1])
