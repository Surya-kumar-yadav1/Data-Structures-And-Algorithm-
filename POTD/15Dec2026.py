class Solution:
    def findFarmland(self, land):
        m, n = len(land), len(land[0])
        ans = []

        for r in range(m):
            for c in range(n):
                if land[r][c] == 1:
                    if (r == 0 or land[r-1][c] == 0) and \
                       (c == 0 or land[r][c-1] == 0):

                        bottom, right = r, c

                        while bottom+1 < m and land[bottom+1][c] == 1:
                            bottom += 1

                        while right+1 < n and land[r][right+1] == 1:
                            right += 1

                        ans.append([r, c, bottom, right])

        return ans
