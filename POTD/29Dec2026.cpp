class Solution {
public:
    int maxProfit(int n, vector<vector<int>>& edges, vector<int>& score) {
        if (edges.empty()) {
            sort(score.begin(), score.end());
            int total = 0;
            for (int i = 0; i < n; i++) total += (i + 1) * score[i];
            return total;
        }

        vector<int> pre(n, 0);
        for (auto& e : edges) pre[e[1]] |= 1 << e[0];

        int full = (1 << n) - 1;
        vector<int> dp(1 << n, -1);
        dp[0] = 0;

        for (int mask = 0; mask < full; mask++) {
            if (dp[mask] < 0) continue;
            int pos = __builtin_popcount(mask) + 1;

            for (int rest = full ^ mask; rest; rest &= rest - 1) {
                int v = __builtin_ctz(rest);
                if ((mask & pre[v]) != pre[v]) continue;

                int next = mask | (1 << v);
                dp[next] = max(dp[next], dp[mask] + pos * score[v]);
            }
        }
        return dp[full];
    }
};
