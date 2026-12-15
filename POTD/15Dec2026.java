class Solution {
    public int[][] findFarmland(int[][] land) {
        int m = land.length, n = land[0].length;
        List<int[]> ans = new ArrayList<>();

        for (int r = 0; r < m; r++) {
            for (int c = 0; c < n; c++) {
                if (land[r][c] == 1 &&
                    (r == 0 || land[r-1][c] == 0) &&
                    (c == 0 || land[r][c-1] == 0)) {

                    int bottom = r, right = c;

                    while (bottom + 1 < m && land[bottom+1][c] == 1)
                        bottom++;

                    while (right + 1 < n && land[r][right+1] == 1)
                        right++;

                    ans.add(new int[]{r, c, bottom, right});
                }
            }
        }

        return ans.toArray(new int[ans.size()][]);
    }
}
